// Compare the current reader with data from a published release.
// Never import or run JavaScript from the baseline checkout.
import { isDeepStrictEqual } from 'node:util';
import { globSync, readFileSync, readdirSync, statSync } from 'node:fs';
import { resolve, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { MOD_NAME, ASSETS_DIR, readPresentation } from './mods/sdd-presentation/presentation.js';
import schema from './mods/sdd-presentation/presentation.schema.json' with {type:'json'};

const mods = 'herdr/mods';
const root = fileURLToPath(new URL('../', import.meta.url));
const stable = /^sdd-v([0-9]+)\.([0-9]+)\.([0-9]+)$/;

// Same release ordering as install.sh. An already published release on
// its own tag build must not be compared with itself.
export function latestStable(releases, current) {
  const tags = releases.filter(r => !r.draft && !r.prerelease && r.published_at &&
    stable.test(r.tag_name) && r.tag_name !== current).map(r => r.tag_name);
  if (!tags.length) throw Error('No published stable SDD release found');
  return tags.sort((a,b) => a.localeCompare(b, 'en', {numeric:true})).at(-1);
}

// The schema uses local refs. Compare each definition exactly once, including
// recursive map and states. Be conservative for regexps and combined rules.
export function checkSchema(previous, next, at = '$') {
  const fail = reason => { throw Error(at + ' · ' + reason); };
  if (previous === false || next === true) return;
  if (next === false) fail('disallowed value');
  for (const field of ['type','$ref','const','pattern']) {
    if (next[field] !== undefined && !isDeepStrictEqual(previous[field],next[field])) fail('changed ' + field);
  }
  if (next.uniqueItems && !previous.uniqueItems) fail('added uniqueItems');
  if (next.additionalProperties !== undefined && next.additionalProperties !== true &&
      !isDeepStrictEqual(previous.additionalProperties,next.additionalProperties)) fail('changed additionalProperties');
  for (const field of ['minimum','exclusiveMinimum','minItems','minLength','minProperties']) {
    if (next[field] > (previous[field] ?? -Infinity)) fail('increased ' + field);
  }
  for (const field of ['maximum','exclusiveMaximum','maxItems','maxLength','maxProperties']) {
    if (next[field] < (previous[field] ?? Infinity)) fail('decreased ' + field);
  }
  for (const key of next.required ?? []) {
    if (!previous.required?.includes(key)) fail('new required field ' + key);
  }
  if (next.enum && (!previous.enum || previous.enum.some(value => !next.enum.includes(value)))) fail('narrower enum');
  for (const group of ['$defs','properties']) {
    for (const [key,rule] of Object.entries(previous[group] ?? {})) {
      if (!Object.hasOwn(next[group] ?? {}, key)) fail('removed ' + key);
      checkSchema(rule, next[group][key], at + '.' + key);
    }
  }
  if (next.items !== undefined) checkSchema(previous.items ?? {}, next.items, at + '[]');
  for (const group of ['oneOf','allOf','anyOf']) {
    const rules = previous[group];
    if (!next[group]) continue;
    if (group !== 'allOf' && rules?.every(r => r.$ref) && next[group].every(r => r.$ref)) {
      for (const ref of rules) {
        if (!next[group].some(r => isDeepStrictEqual(r,ref))) fail('removed or changed ' + ref.$ref);
      }
    } else if (!isDeepStrictEqual(rules,next[group])) fail('changed ' + group);
  }
}

// A new generation is explicit, local to one mod, and independent of the
// release number. Dropping a directory by accident must fail CI.
export function generation(oldName, names) {
  const [,base,n] = /^(.*?)(?:-v([1-9]\d*))?$/.exec(oldName);
  const next = base + '-v' + (Number(n ?? 1) + 1);
  if (names.includes(oldName)) return oldName;
  if (names.includes(next)) return next;
  throw Error('Missing mod ' + oldName + '. For an intentional break name the new generation ' + next);
}

const json = file => JSON.parse(readFileSync(file,'utf8'));
const names = dir => readdirSync(dir,{withFileTypes:true}).filter(e=>e.isDirectory()).map(e=>e.name);

export async function checkRelease(dir, tag) {
  if (!stable.test(tag)) throw Error('Expected a stable sdd-vX.Y.Z tag');
  const current = names(resolve(root,mods));
  const palette = json(resolve(root,mods,MOD_NAME,'mod.json')).palette;
  if (!palette.some(p=>p.command === 'tab.new' && p.args.mod === MOD_NAME)) throw Error('Incorrect viewer name in palette');
  // Locate the sibling modules in the tagged checkout independently of this checkout.
  const manifests = globSync('**/cli/go.mod',{cwd:dir});
  if (manifests.length !== 1) throw Error('Expected one CLI module in ' + dir);
  const baseline = resolve(dir,manifests[0],'../..');
  const old = resolve(baseline,mods);
  console.log('Herdr compatibility baseline: ' + tag);
  // The first stable releases predate the Herdr bundle. A checkout or API
  // failure, or a missing bundle in a subsequent release, is a real failure.
  if (!statSync(old,{throwIfNoEntry:false}) && tag.localeCompare('sdd-v0.1.0','en',{numeric:true}) <= 0) {
    console.log('No Herdr mods in this release. The first stable bundle will become the baseline.');
    return;
  }
  const prior = names(old);
  if (!prior.length) throw Error('Empty baseline bundle');
  for (const name of prior) {
    const target = generation(name,current);
    if (target !== name) {
      console.log('Incompatible generation declared: ' + name + ' → ' + target);
      continue;
    }
    for (const file of readdirSync(join(old,name)).filter(f=>f.endsWith('.schema.json'))) {
      checkSchema(json(join(old,name,file)),json(resolve(root,mods,name,file)),name + '/' + file);
    }
    if (name === MOD_NAME) {
      const example = resolve(baseline,'herdr/examples/sdd-spec');
      const deck = await readPresentation(schema, file=>readFileSync(join(example,file),'utf8'));
      for (const {body} of deck.slides) {
        if (body.image && !statSync(join(example,ASSETS_DIR,body.image)).isFile()) throw Error('Missing asset ' + body.image);
      }
      console.log(name + ' read ' + deck.slides.length + ' slides and ' + deck.sources.length + ' sources from ' + tag);
    }
    console.log(name + ' compatible with ' + tag);
  }
}

if (import.meta.main) {
  if (process.argv[2] === '--stable-tag') {
    const releases = readFileSync(0,'utf8').trim().split(/\r?\n/).filter(Boolean).map(s=>JSON.parse(s));
    console.log(latestStable(releases,process.argv[3]));
  } else {
    await checkRelease(process.argv[2],process.argv[3]);
  }
}
