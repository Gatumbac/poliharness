import assert from 'node:assert/strict';
import { describe, it } from 'node:test';
import { initMenu } from '../src/lib/menu.ts';

// Minimal stand-ins for the DOM. They record listeners so a test can fire an event.
function fake(initial: Record<string, string> = {}) {
  const attributes = new Map(Object.entries(initial));
  const listeners = new Map<string, Array<(event: unknown) => void>>();
  const element = {
    focused: 0,
    getAttribute: (name: string) => attributes.get(name) ?? null,
    setAttribute: (name: string, value: string) => void attributes.set(name, value),
    toggleAttribute: (name: string, force?: boolean) => {
      if (force) attributes.set(name, '');
      else attributes.delete(name);
      return Boolean(force);
    },
    has: (name: string) => attributes.has(name),
    focus: () => void (element.focused += 1),
    addEventListener: (type: string, listener: (event: unknown) => void) => {
      listeners.set(type, [...(listeners.get(type) ?? []), listener]);
    },
    fire: (type: string, event: unknown = {}) => (listeners.get(type) ?? []).forEach((l) => l(event)),
  };
  return element;
}

function setup() {
  const toggle = fake({ 'aria-expanded': 'false' });
  const menu = fake();
  const wide = Object.assign(fake(), { matches: false });
  const doc = fake();
  initMenu({
    toggle: toggle as unknown as HTMLElement,
    menu: menu as unknown as HTMLElement,
    wide: wide as unknown as MediaQueryList,
    doc: doc as unknown as Document,
  });
  return { toggle, menu, wide, doc };
}

const expanded = (toggle: ReturnType<typeof fake>) => toggle.getAttribute('aria-expanded');

describe('mobile menu', () => {
  it('starts closed and opens and closes with the button', () => {
    const { toggle, menu } = setup();
    assert.equal(expanded(toggle), 'false');
    assert.equal(menu.has('data-open'), false);

    toggle.fire('click');
    assert.equal(expanded(toggle), 'true');
    assert.equal(menu.has('data-open'), true);

    toggle.fire('click');
    assert.equal(expanded(toggle), 'false');
    assert.equal(menu.has('data-open'), false);
  });

  it('closes on Escape and returns focus to the button', () => {
    const { toggle, menu, doc } = setup();
    toggle.fire('click');
    doc.fire('keydown', { key: 'Escape' });
    assert.equal(expanded(toggle), 'false');
    assert.equal(menu.has('data-open'), false);
    assert.equal(toggle.focused, 1);
  });

  it('ignores Escape while closed and other keys while open', () => {
    const { toggle, doc } = setup();
    doc.fire('keydown', { key: 'Escape' });
    assert.equal(toggle.focused, 0);

    toggle.fire('click');
    doc.fire('keydown', { key: 'Enter' });
    assert.equal(expanded(toggle), 'true');
  });

  it('closes when a page link is chosen but not when other text is clicked', () => {
    const { toggle, menu } = setup();
    toggle.fire('click');
    menu.fire('click', { target: { closest: () => null } });
    assert.equal(expanded(toggle), 'true');

    menu.fire('click', { target: { closest: (selector: string) => (selector === 'a' ? {} : null) } });
    assert.equal(expanded(toggle), 'false');
  });

  it('resets when the screen becomes wide and stays put when it narrows', () => {
    const { toggle, menu, wide } = setup();
    toggle.fire('click');
    wide.fire('change', { matches: false });
    assert.equal(expanded(toggle), 'true');

    wide.fire('change', { matches: true });
    assert.equal(expanded(toggle), 'false');
    assert.equal(menu.has('data-open'), false);
  });
});
