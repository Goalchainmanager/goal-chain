'use strict';
// Copy actual module notices; do not assume the application's license covers dependencies.
const fs = require('node:fs');
const path = require('node:path');
function parseStream(text) {
  const result = [];
  let depth = 0, quoted = false, escaped = false, start = -1;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quoted) {
      if (escaped) escaped = false;
      else if (c === '\\') escaped = true;
      else if (c === '"') quoted = false;
    } else if (c === '"') quoted = true;
    else if (c === '{') { if (!depth) start = i; depth++; }
    else if (c === '}') { if (!--depth) result.push(JSON.parse(text.slice(start, i + 1))); }
  }
  if (depth || quoted) throw new Error('Incomplete Go module inventory');
  return result;
}
function collect(build) {
  const destination = path.join(build, 'dependency-licenses');
  function writableDirectories(directory) {
    if (!fs.existsSync(directory) || !fs.lstatSync(directory).isDirectory()) return;
    fs.chmodSync(directory, 0o755);
    for (const entry of fs.readdirSync(directory, { withFileTypes: true })) {
      if (entry.isDirectory()) writableDirectories(path.join(directory, entry.name));
    }
  }
  // Go's verified cache is read-only. Copies must not inherit unremovable dirs.
  writableDirectories(destination);
  fs.rmSync(destination, { recursive: true, force: true });
  fs.mkdirSync(destination);
  const modules = parseStream(fs.readFileSync(path.join(build, 'dependencies.jsonstream'), 'utf8'));
  const linked = new Set(JSON.parse(fs.readFileSync(path.join(build, 'linked-modules.json'), 'utf8')));
  const inventory = [];
  for (const item of modules) {
    const module = item.Replace || item;
    if (item.Main) continue;
    const record = { module: item.Path, version: item.Version, replacement: item.Replace?.Path,
      usedByNode: linked.has(item.Path), sourceDownloaded: !!module.Dir, notices: [] };
    if (!module.Dir) {
      if (record.usedByNode) throw new Error(`Missing used module source for ${item.Path}`);
      record.noticeReviewRequired = false;
      inventory.push(record);
      continue;
    }
    const id = `${item.Path}@${item.Version || 'local'}`.replace(/[^a-zA-Z0-9._@-]/g, '_');
    const target = path.join(destination, id);
    fs.mkdirSync(target);
    for (const entry of fs.readdirSync(module.Dir, { withFileTypes: true })) {
      if (entry.isFile() && /(^|[._-])(licen[cs]e|copying|notice|authors)([._-]|$)/i.test(entry.name) && !entry.name.endsWith('.go')) {
        fs.copyFileSync(path.join(module.Dir, entry.name), path.join(target, entry.name));
        record.notices.push(entry.name);
      } else if (entry.isDirectory() && /^(licenses|legal)$/i.test(entry.name)) {
        fs.cpSync(path.join(module.Dir, entry.name), path.join(target, entry.name), { recursive: true, dereference: false });
        writableDirectories(path.join(target, entry.name));
        record.notices.push(entry.name + '/');
      }
    }
    if (!record.notices.length && item.Path === 'github.com/holiman/bloomfilter/v2' && item.Version === 'v2.0.3') {
      const name = 'holiman-bloomfilter-v2-MIT-LICENSE.txt';
      fs.copyFileSync(path.join(__dirname, '../licenses', name), path.join(target, name));
      record.notices.push(name);
      record.noticeSource = 'Pinned repository-root MIT text plus copyright headers retained in module sources; see licenses/README.md';
    }
    // Explicit missing notices are review items, never silently assigned Apache.
    record.noticeReviewRequired = record.usedByNode && !record.notices.length;
    inventory.push(record);
  }
  fs.writeFileSync(path.join(destination, 'inventory.json'), JSON.stringify(inventory, null, 2) + '\n');
  console.log(`Preserved notices for ${inventory.length} dependency modules; inspect noticeReviewRequired entries before a stable release.`);
}
module.exports = { collect, parseStream };
