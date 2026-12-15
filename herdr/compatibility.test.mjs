import test from 'node:test';
import assert from 'node:assert/strict';
import { checkSchema, generation, latestStable } from './compatibility.mjs';
import schema from '../cli/internal/herdr/mods/sdd-presentation/presentation.schema.json' with {type:'json'};
import { MOD_NAME, readPresentation } from '../cli/internal/herdr/mods/sdd-presentation/presentation.js';
import mod from '../cli/internal/herdr/mods/sdd-presentation/mod.json' with {type:'json'};

test('сравнение берёт стабильный релиз SDD, исключая текущий тег, RC, черновики и посторонние релизы', () => {
  const published = tag_name => ({tag_name, draft:false, prerelease:false, published_at:'2026-12-01'});
  const releases = [
    published('sdd-v1.10.0'), published('sdd-v1.9.9'), published('sdd-v1.11.0-rc.2'),
    {...published('sdd-v2.0.0'),prerelease:true}, {...published('sdd-v3.0.0'),draft:true},
    {...published('sdd-v4.0.0'),published_at:null}, published('v6.0.0')
  ];
  assert.equal(latestStable(releases),'sdd-v1.10.0');
  assert.equal(latestStable(releases,'sdd-v1.10.0'),'sdd-v1.9.9');
  assert.throws(()=>latestStable(releases.slice(2)),/No published stable/);
});

test('совместимые релизы сохраняют имя мода, новое поколение меняет имя только одного мода', () => {
  assert.ok(mod.palette.some(item=>item.args.mod===MOD_NAME));
  const next = ['sdd-example-v2',MOD_NAME];
  assert.equal(generation(MOD_NAME,next),MOD_NAME);
  assert.equal(generation('sdd-example',next),'sdd-example-v2');
  assert.equal(generation('sdd-example-v2',['sdd-example-v3']),'sdd-example-v3');
  assert.throws(()=>generation(MOD_NAME,['sdd-other']),/Missing mod/);
});

test('версия SDD в презентации необязательна, версии одного поколения используют один формат', async () => {
  const load = sddVersion => readPresentation(schema, name => JSON.stringify(name==='presentation.json'
    ? {title:'Пример',slides:['one'],sddVersion} : {title:'Начало',body:{kind:'cover'}}));
  for (const v of [undefined,'dev','1.2.3','1.2.3-rc.1']) assert.equal((await load(v)).sddVersion,v);
  await assert.rejects(load('latest'),/sddVersion/);
});

test('проверка схем замечает потерю полей, видов слайдов и допустимых значений, включая вложенные', () => {
  const check = change => {
    const copy = structuredClone(schema);
    change(copy.$defs);
    checkSchema(schema,copy);
  };
  check(d=>{ d.manifest.properties.author = {$ref:'#/$defs/text'}; });
  check(d=>{ d.choice.properties.layout.enum.push('grid'); });
  assert.throws(()=>check(d=>{ d.manifest.required.push('sddVersion'); }),/manifest.*required.*sddVersion/);
  assert.throws(()=>check(d=>{ delete d.states.properties.states.items.properties.inside; }),/states.*inside/);
  assert.throws(()=>check(d=>{ d.slide.properties.body.oneOf.pop(); }),/body.*summary/);
  assert.throws(()=>check(d=>{ d.choice.properties.layout.enum.pop(); }),/layout.*enum/);
  assert.throws(()=>check(d=>{ d.id.pattern='[a-z]'; }),/id.*pattern/);
  assert.throws(()=>check(d=>{ d.ids.minItems=2; }),/ids.*minItems/);
  assert.throws(()=>check(d=>{ d.ids.items=false; }),/ids.*disallowed/);
  assert.throws(()=>check(d=>{ d.text.maxLength=10; }),/text.*maxLength/);
  assert.throws(()=>check(d=>{ d.component.allOf.push({$ref:'#/$defs/id'}); }),/component.*allOf/);
});
