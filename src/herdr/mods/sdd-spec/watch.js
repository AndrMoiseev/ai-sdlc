import {dirname, join} from 'path';

// A selector returns only the requested detail. Keep the base document for
// navigation and fetch the full answer or report only while its popup is open.
export function readResult({code, stdout, stderr}) {
  let reply;
  try { reply = JSON.parse(stdout); } catch { /* report the CLI diagnostic below */ }
  if (code !== 0 || !reply?.ok || !reply.result)
    throw Error(reply?.error?.message || stderr || 'Не удалось прочитать спецификацию.');
  return reply.result;
}

export async function readView(request, page) {
  const document = await request();
  if (page?.review && document.state?.review?.review_id === page.id) {
    const {review} = await request('--review', page.id);
    document.review = review;
  } else if (page && (page.event || page.pending) && /^J-/.test(page.id) &&
      Number(page.id.slice(2)) <= document.event_count) {
    const {history} = await request('--event', page.id);
    document.history = history;
  }
  return JSON.stringify(document);
}

// Register the next watch immediately, even if the previous save is still
// being read. Coalesce writes to several files and serialize reader calls.
export function follow(file, cx, {watchFolder, read, update, failed}) {
  const dir = dirname(file);
  const inputs = new Set([dir, ...['spec.md', 'design.md', 'tasks.md', 'context.md',
    'decisions.jsonl'].map(name => join(dir, name))]);
  let closed = false, pending, queued, reading = false, dirty = false;
  let retry = true, lastRead = 0, previous;
  function reload(cx) {
    if (closed) return;
    if (reading) { dirty = true; return; }
    reading = true;
    cx.spawn(async cx => {
      try {
        const raw = await read(file);
        if (!closed && raw !== previous) {
          retry = update(raw);
          previous = raw;
          cx.notify();
        }
      } catch (err) {
        previous = undefined;
        retry = true;
        if (!closed) { failed(err); cx.notify(); }
      } finally {
        lastRead = Date.now();
        reading = false;
        if (dirty) { dirty = false; reload(cx); }
      }
    });
  }

  cx.spawn(async cx => {
    while (!closed) {
      try {
        pending = watchFolder(dir);
        const paths = await pending;
        if (closed) return;
        if (paths.length) {
          if (!queued && paths.some(path => inputs.has(path))) {
            queued = cx.timer.after(140, cx => { queued = null; reload(cx); });
          }
          continue;
        }
      } catch { /* The directory may not exist yet, or the watch limit was reached. */ }
      pending = null;
      await cx.sleep(2000);
    }
  });
  // Local history can change without any project file notification.
  // Never watch the whole project while waiting for the change directory.
  cx.timer.every(2000, cx => {
    if (!reading && (retry || !pending || Date.now() - lastRead >= 10000)) reload(cx);
  });
  reload(cx);
  return {
    refresh: () => reload(cx),
    stop: () => { closed = true; pending?.cancel(); }
  };
}
