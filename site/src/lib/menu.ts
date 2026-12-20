// Behavior of the mobile menu, kept apart from the component so tests can drive
// it with small fakes. Without JavaScript the menu is always visible and the
// toggle button stays hidden, so nothing here is required to reach a page link.

export interface MenuParts {
  toggle: HTMLElement;
  menu: HTMLElement;
  /** Matches when the viewport is wide enough that the menu is always shown. */
  wide: Pick<MediaQueryList, 'matches' | 'addEventListener'>;
  doc: Pick<Document, 'addEventListener'>;
}

export function initMenu({ toggle, menu, wide, doc }: MenuParts): void {
  const isOpen = () => toggle.getAttribute('aria-expanded') === 'true';

  const set = (open: boolean) => {
    toggle.setAttribute('aria-expanded', String(open));
    menu.toggleAttribute('data-open', open);
  };

  toggle.addEventListener('click', () => set(!isOpen()));

  // Escape closes the menu and returns focus to the button that opened it.
  doc.addEventListener('keydown', (event) => {
    if ((event as KeyboardEvent).key === 'Escape' && isOpen()) {
      set(false);
      toggle.focus();
    }
  });

  // Choosing a page link closes the menu so the section is visible.
  menu.addEventListener('click', (event) => {
    const target = event.target as Element | null;
    if (target?.closest('a')) set(false);
  });

  // Growing past the breakpoint shows the full navigation, so reset the state.
  wide.addEventListener('change', (event) => {
    if ((event as MediaQueryListEvent).matches) set(false);
  });
}
