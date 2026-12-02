const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const path = require('node:path');

function loadPage(markups = new Map()) {
  const element = () => ({ style: {}, dataset: {}, classList: { toggle() {}, add() {}, remove() {} }, setAttribute() {}, appendChild() {}, querySelectorAll() { return []; } });
  const view = element();
  view.querySelector = selector => {
    assert.equal(selector, '.doc');
    return { replaceChildren: fragment => { view.renderedDoc = markupHTML(fragment.querySelectorAll('*')); } };
  };
  const context = vm.createContext({
    URL, URLSearchParams, console, setTimeout, clearTimeout,
    location: { href: 'https://registry.example/', search: '', hash: '' },
    history: { replaceState() {} },
    navigator: { language: 'en' }, localStorage: { getItem() { return null; }, setItem() {} },
    window: { addEventListener() {}, scrollTo() {}, SOKEL_CATALOG: require('../site/catalog.js'),
      marked: markups.size ? { parse: text => markupHTML(markups.get(text)) } : undefined },
    document: { documentElement: element(), getElementById: id => id === 'view' ? view : element(), querySelectorAll() { return []; }, querySelector: element, addEventListener() {}, createElement: () => inertTemplate(markups) },
    fetch: () => new Promise(() => {}),
  });
  vm.runInContext(fs.readFileSync(path.join(__dirname, '../site/app.js'), 'utf8'), context);
  return code => vm.runInContext(code, context);
}

test('English-source cards translate into Chinese while preserving English defaults', () => {
  const run = loadPage();
  run(`globalThis.entry = { label: 'Read cells', i18n: {'zh-CN': {label: '读取单元格'}} };`);
  assert.equal(run(`LANG = 'en'; cardText(entry, 'label')`), 'Read cells');
  assert.equal(run(`LANG = 'zh'; cardText(entry, 'label')`), '读取单元格');
  assert.equal(run(`cardText({label:'Untranslated'}, 'label')`), 'Untranslated');
});

test('detail labels and complete guides follow language switches without refetching', () => {
  const run = loadPage();
  run(`CUR = {c: {locales: {'zh-CN': {'Read cells':'读取单元格', '# Guide':'# 使用说明'}}}};`);
  assert.equal(run(`LANG = 'zh'; tr('Read cells')`), '读取单元格');
  assert.equal(run(`tr('# Guide')`), '# 使用说明');
  assert.equal(run(`LANG = 'en'; tr('Read cells')`), 'Read cells');
  assert.equal(run(`LANG = 'zh'; tr('Read cells')`), '读取单元格');
});

test('legacy Chinese-source plugins and zh locale aliases remain supported', () => {
  const run = loadPage();
  run(`globalThis.entry = {label:'读取', i18n:{en:{label:'Read'}}}; CUR = {c:{locales:{en:{'读取':'Read'}}}};`);
  assert.equal(run(`LANG = 'en'; cardText(entry, 'label')`), 'Read');
  assert.equal(run(`tr('读取')`), 'Read');
  assert.equal(run(`LANG = 'zh'; tr('读取')`), '读取');
  run(`CUR = {c:{locales:{zh:{'Read':'读取'}}}};`);
  assert.equal(run(`tr('Read')`), '读取');
});

test('the actual documentation tab renders the selected translation', () => {
  const run = loadPage();
  run(`tab = 'doc'; CUR = {c:{doc:'# Guide',locales:{'zh-CN':{'# Guide':'# 使用说明'}}}};`);
  assert.match(run(`LANG = 'zh'; tabBody(CUR.c)`), /使用说明/);
  assert.match(run(`LANG = 'en'; tabBody(CUR.c)`), /Guide/);
});

// Model the inert template boundary. The Markdown parser is a fixture so the
// production renderer's element and attribute policy runs in the regular CI.
function markupHTML(nodes) {
  const escape = text => String(text).replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('"', '&quot;');
  return nodes.filter(node => !node.removed).map(node => {
    const attrs = node.attributes.map(({ name, value }) => ` ${name}="${escape(value)}"`).join('');
    return `<${node.localName}${attrs}>${escape(node.text)}</${node.localName}>`;
  }).join('');
}

function htmlNode(localName, text, attrs = {}) {
  const values = new Map(Object.entries(attrs));
  return {
    localName, text, namespaceURI: 'http://www.w3.org/1999/xhtml',
    get attributes() { return [...values].map(([name, value]) => ({ name, value })); },
    getAttribute(name) { return values.get(name) ?? null; },
    setAttribute(name, value) { values.set(name, value); },
    removeAttribute(name) { values.delete(name); },
    remove() { this.removed = true; },
  };
}

function inertTemplate(markups) {
  let nodes;
  return {
    set innerHTML(html) {
      nodes = [...markups.values()].find(fixture => markupHTML(fixture) === html);
      assert.ok(nodes, 'The inert template receives the parser output');
    },
    content: { querySelectorAll: () => nodes },
  };
}

test('the detail tab keeps useful markup while constraining both source and translated guides', () => {
  const markups = new Map([
    ['English guide', [
      htmlNode('h2', 'English guide', { id: 'contributor-heading' }),
      htmlNode('a', 'Read more', { href: './documentation', title: 'Guide', class: 'decorated' }),
      htmlNode('a', 'Contact', { href: 'mailto:doc@example.test' }),
      htmlNode('img', '', { src: 'https://images.example.test/demo.png', alt: 'Example diagram' }),
      htmlNode('form', 'Feedback', { action: './feedback' }),
    ]],
    ['中文指南', [
      htmlNode('h2', '中文指南'),
      htmlNode('a', '外部说明', { href: 'https://docs.example.test/', title: '帮助' }),
      htmlNode('a', '本地文件', { href: 'file:///sample' }),
      htmlNode('input', '', { type: 'checkbox', checked: '' }),
      htmlNode('input', '', { type: 'text', name: 'field' }),
    ]],
  ]);
  const run = loadPage(markups);
  run(`tab = 'doc'; CUR = {
    entry: { ref: 'fixture/guide', name: 'guide' },
    c: { doc: 'English guide', locales: { 'zh-CN': { 'English guide': '中文指南' } } },
  };`);

  const en = run(`LANG = 'en'; renderDetail(CUR.entry, CUR.c); document.getElementById('view').renderedDoc`);
  assert.match(en, /<h2>English guide<\/h2>/);
  assert.match(en, /<a href="https:\/\/registry\.example\/documentation" title="Guide">Read more<\/a>/);
  assert.match(en, /<img src="https:\/\/images\.example\.test\/demo\.png" alt="Example diagram">/);
  assert.match(en, /<a>Contact<\/a>/);
  assert.doesNotMatch(en, /contributor-heading|decorated|<form|mailto:/);

  const zh = run(`LANG = 'zh'; renderDetail(CUR.entry, CUR.c); document.getElementById('view').renderedDoc`);
  assert.match(zh, /<h2>中文指南<\/h2>/);
  assert.match(zh, /<a href="https:\/\/docs\.example\.test\/" title="帮助">外部说明<\/a>/);
  assert.match(zh, /<a>本地文件<\/a>/);
  assert.match(zh, /type="checkbox" checked="" disabled=""/);
  assert.doesNotMatch(zh, /file:|type="text"/);
});

test('both advisory views link only to absolute web URLs', () => {
  const run = loadPage();
  run(`
    globalThis.advisory = {
      ref: 'acme/sample', severity: 'warn', reason: 'Example advisory',
      versions: ['1.0.0'], url: 'ftp://support.example/notice'
    };
    globalThis.view = document.getElementById('view');
    document.getElementById = () => view;
    advReady = true;
    ADV = [advisory];
  `);
  assert.match(run('advPanel(advisory)'), /Example advisory/);
  assert.doesNotMatch(run('advPanel(advisory)'), /ftp:/);
  assert.doesNotMatch(run('showAdvisories(); view.innerHTML'), /ftp:/);
  run(`advisory.url = 'https://support.example/notice?a=1&b=2'`);
  assert.match(run('advPanel(advisory)'), /href="https:\/\/support.example\/notice\?a=1&amp;b=2"/);
  assert.match(run('showAdvisories(); view.innerHTML'), /href="https:\/\/support.example\/notice\?a=1&amp;b=2"/);
});

test('advisory ranges ignore outer whitespace and order numeric prereleases', () => {
  const run = loadPage();
  assert.equal(run(`versionHits('  <v1.0.0-rc.10  ', '1.0.0-rc.2')`), true);
  assert.equal(run(`versionHits('  >=v1.0.0-rc.10  ', '1.0.0-rc.2')`), false);
  assert.equal(run(`versionHits('  >=v1.0.0-rc.10  ', '1.0.0-rc.10')`), true);
  assert.equal(run(`versionHits('  v1.0.0-rc.10  ', '1.0.0-rc.10')`), true);
  assert.equal(run(`versionHits('<1.0.0-7beta', '1.0.0-99999999999999999999')`), true);
  assert.equal(run(`versionHits('<1.0.0-rc.99999999999999999999', '1.0.0-rc.99999999999999999998')`), true);
  assert.equal(run(`versionHits('1.0.0-rc.002', '1.0.0-rc.2')`), true);
});

test('operation and event fields expose nested names, types and translated descriptions', () => {
  const run = loadPage();
  const html = run(`
    LANG = 'en';
    CUR = { c: { locales: { en: { '业务记录编号': 'Record identifier' } } } };
    fieldList([{
      name: 'rows', type: 'array', fields: [
        { name: 'record & id', type: 'string', required: true, desc: '业务记录编号' },
        { name: 'attributes', type: 'json', valueType: { type: 'json', fields: [
          { name: 'enabled', type: 'boolean' }
        ] } },
        { name: 'target', type: 'json', oneOf: [{ name: 'entry', type: 'json', fields: [
          { name: 'path', type: 'string' }
        ] }] }
      ]
    }]);
  `);
  assert.match(html, /<summary>Item fields<\/summary>/);
  assert.match(html, /<code>record &amp; id<\/code>[\s\S]*?<span class="req">\*<\/span>/);
  assert.match(html, /Record identifier/);
  assert.match(html, /<summary>Map value<\/summary>[\s\S]*?<code>enabled<\/code>/);
  assert.match(html, /<summary>Alternatives<\/summary>[\s\S]*?<code>entry<\/code>[\s\S]*?<code>path<\/code>/);
});
