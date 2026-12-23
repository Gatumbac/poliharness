const root = document.documentElement;
const en = root.lang === 'en';
root.classList.add('enhanced');
const theme = document.querySelector<HTMLElement>('.theme')!;
for (const input of theme.querySelectorAll('input')) {
  input.checked = input.value === (root.dataset.theme ?? 'auto');
  input.onchange = () => {
    if (input.value === 'auto') delete root.dataset.theme;
    else root.dataset.theme = input.value;
    try {
      localStorage.setItem('poli-theme', input.value);
    } catch {}
  };
}
theme.hidden = false;

const menu = document.querySelector<HTMLButtonElement>('#menu')!;
const nav = document.querySelector('nav')!;
menu.hidden = false;
function toggle(open: boolean) {
  menu.setAttribute('aria-expanded', String(open));
  nav.classList.toggle('open', open);
}
menu.onclick = () => toggle(!nav.classList.contains('open'));
const mobile = matchMedia('(max-width: 900px)');
const tools = menu.parentElement!;
function arrangeNavigation() {
  toggle(false);
  if (mobile.matches) {
    tools.after(nav);
    nav.append(theme);
  } else {
    tools.before(nav);
    tools.querySelector('.cta')!.before(theme);
  }
}
arrangeNavigation();
mobile.addEventListener('change', arrangeNavigation);
nav.onclick = (event) => {
  if ((event.target as Element).closest('a')) toggle(false);
};
function closeOutside(event: Event) {
  const target = event.target as Node;
  if (!menu.contains(target) && !nav.contains(target)) toggle(false);
}
document.addEventListener('focusin', closeOutside);
document.addEventListener('pointerdown', closeOutside);
document.addEventListener('keydown', (e) => {
  if (e.key === 'Escape' && nav.classList.contains('open')) {
    toggle(false);
    menu.focus();
  }
});
const language = document.querySelector<HTMLAnchorElement>('[data-language]')!;
language.onclick = () => {
  language.hash = location.hash;
};

for (const button of document.querySelectorAll<HTMLButtonElement>('[data-copy]')) {
  if (
    !document.body.dataset.release &&
    !['localhost', '127.0.0.1', '[::1]'].includes(location.hostname)
  )
    continue;
  button.hidden = false;
  const code = button.parentElement!.querySelector('code')!;
  const output = button.parentElement!.querySelector('output')!;
  let timeout: number;
  button.onclick = async () => {
    clearTimeout(timeout);
    try {
      await navigator.clipboard.writeText(code.textContent!);
      output.value = en ? 'Copied' : 'Copiado';
      timeout = window.setTimeout(() => (output.value = ''), 2500);
    } catch {
      const range = document.createRange();
      range.selectNodeContents(code);
      const selection = window.getSelection();
      selection?.removeAllRanges();
      selection?.addRange(range);
      output.value = en ? 'Copy the selected text' : 'Copia el texto seleccionado';
    }

  };
}

const switcher = document.querySelector<HTMLElement>('.switcher')!;
switcher.hidden = false;
const buttons = switcher.querySelectorAll('button');
function show(id: string) {
  for (const button of buttons) {
    const panel = document.getElementById(button.getAttribute('aria-controls')!)!;
    panel.hidden = panel.id !== id;
    button.setAttribute('aria-pressed', String(!panel.hidden));
  }
}
for (const button of buttons) {
  button.onclick = () => show(button.getAttribute('aria-controls')!);
}
show(document.querySelector('.scene:target')?.id ?? 'tasks');

const dialog = document.querySelector('dialog')!;
for (const button of document.querySelectorAll<HTMLButtonElement>('[data-expand]')) {
  button.hidden = false;
  button.onclick = () => {
    dialog.querySelector('div')!.replaceChildren(button.closest('figure')!.cloneNode(true));
    dialog.showModal();
  };
}
dialog.onclose = () => dialog.querySelector('div')!.replaceChildren();
