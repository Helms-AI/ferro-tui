const files = import.meta.glob<string>('./screens/*.txt', { query: '?raw', import: 'default', eager: true });

interface Screen { readonly ground: string; readonly html: string }

/** A recorded screen. The first line of each file is its background colour. */
function screen(name: string): Screen {
  const text = files[`./screens/${name}.txt`];
  if (text === undefined) throw new Error(`No recorded screen named ${name}`);
  const end = text.indexOf('\n');
  return { ground: text.slice(0, end), html: text.slice(end + 1).replace(/\n$/, '') };
}

/** Draws a screen from the top down, the way a terminal does. The files are our own recordings, so their HTML is safe. */
function draw(box: HTMLElement, name: string, moving: boolean): void {
  const { ground, html } = screen(name);
  const pre = box.querySelector('pre');
  if (!pre) return;
  pre.innerHTML = html;
  box.style.backgroundColor = ground;
  if (moving && !matchMedia('(prefers-reduced-motion: reduce)').matches) {
    pre.animate([{ clipPath: 'inset(0 0 100% 0)' }, { clipPath: 'inset(0)' }], { duration: 260, easing: 'steps(17)' });
  }
}

/** Fits the grid to its box. A plain pixel size is the only kind that WebKit zooms correctly. */
function fit(box: HTMLElement): void {
  const pre = box.querySelector('pre');
  if (!pre) return;
  const style = getComputedStyle(pre);
  const cols = Number(style.getPropertyValue('--cols'));
  const rows = Number(style.getPropertyValue('--rows'));
  const inside = getComputedStyle(box);
  const width = box.clientWidth - parseFloat(inside.paddingLeft) - parseFloat(inside.paddingRight);
  const height = box.dataset['size'] ? box.clientHeight - parseFloat(inside.paddingTop) : Infinity;
  pre.style.fontSize = `${Math.min((width * 0.97) / cols / 0.6, (height * 0.97) / rows / 1.3).toFixed(3)}px`;
}

const says: Readonly<Record<string, string>> = {
  project: 'Your files on the left, the source beside them.',
  'check-fail': 'The check fails: type mismatch in function return.',
  'check-pass': 'One line changed. The check passes.',
  runs: 'Your last five runs. The old result is marked stale.',
  chat: 'Ask an agent, or type a command such as /check.',
  actions: 'Every action, found by name.',
};

const upright = matchMedia('(max-aspect-ratio: 1/1)');
const narrow = matchMedia('(max-width: 1799px)');
const size = (): string => (upright.matches ? 'phone' : narrow.matches ? 'mid' : 'wide');

const chosen = (root: ParentNode, name: string): string => root.querySelector<HTMLInputElement>(`input[name="${name}"]:checked`)?.value ?? '';

export function startScreens(): void {
  const machine = document.querySelector<HTMLElement>('[data-screens] .screen');
  const line = document.getElementById('says');
  const sample = document.querySelector<HTMLElement>('[data-themes] .sample');
  if (!machine || !line || !sample) throw new Error('The page has no screens');

  const show = (moving: boolean): void => {
    const name = chosen(document, 'screen');
    machine.dataset['size'] = size();
    draw(machine, `${size()}-${name}`, moving);
    fit(machine);
    if (moving) line.textContent = says[name] ?? '';
  };
  const paint = (moving: boolean): void => draw(sample, `theme-${chosen(document, 'theme')}`, moving);

  for (const input of document.querySelectorAll('input[name="screen"]')) input.addEventListener('change', () => show(true));
  for (const input of document.querySelectorAll('input[name="theme"]')) input.addEventListener('change', () => paint(true));
  for (const query of [upright, narrow]) query.addEventListener('change', () => show(false));
  const watch = new ResizeObserver(entries => {
    // In the next frame: fitting the text changes sizes, and the watcher may not do that itself.
    requestAnimationFrame(() => { for (const { target } of entries) if (target instanceof HTMLElement) fit(target); });
  });
  watch.observe(machine);
  watch.observe(sample);
  show(false);
  paint(false);
}
