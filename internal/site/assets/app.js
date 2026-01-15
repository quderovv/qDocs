const themeToggle = document.querySelector('[data-theme-toggle]');
const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
const storedTheme = localStorage.getItem('qdocs-theme');
const initialTheme = storedTheme || (prefersDark ? 'dark' : 'light');

function setTheme(theme) {
  document.documentElement.setAttribute('data-theme', theme);
  localStorage.setItem('qdocs-theme', theme);
  const icon = document.querySelector('[data-theme-icon]');
  if (icon) {
    icon.textContent = theme === 'dark' ? 'light_mode' : 'dark_mode';
  }
}

setTheme(initialTheme);

if (themeToggle) {
  themeToggle.addEventListener('click', () => {
    const next = document.documentElement.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
    setTheme(next);
  });
}

const mobileToggle = document.querySelector('[data-mobile-toggle]');
const sidebar = document.querySelector('[data-sidebar]');
if (mobileToggle && sidebar) {
  mobileToggle.addEventListener('click', () => {
    sidebar.classList.toggle('open');
  });
}

const searchInput = document.querySelector('[data-search]');
const searchResults = document.querySelector('[data-search-results]');
let searchIndex = null;

async function loadSearchIndex() {
  if (searchIndex) return searchIndex;
  try {
    const indexFile = searchInput ? searchInput.getAttribute('data-search-index') : '/assets/search.json';
    const response = await fetch(indexFile || '/assets/search.json');
    if (!response.ok) return [];
    searchIndex = await response.json();
    return searchIndex;
  } catch {
    return [];
  }
}

const toast = document.querySelector('[data-toast]');
const toastText = document.querySelector('[data-toast-text]');
let toastTimer = null;

function showToast(message) {
  if (!toast || !toastText) return;
  toastText.textContent = message;
  toast.classList.remove('sticky');
  toast.classList.add('show');
  if (toastTimer) clearTimeout(toastTimer);
  toastTimer = setTimeout(() => {
    toast.classList.remove('show');
  }, 1800);
}

function showToastPersistent(message) {
  if (!toast || !toastText) return;
  toastText.textContent = message;
  toast.classList.add('show', 'sticky');
  if (toastTimer) {
    clearTimeout(toastTimer);
    toastTimer = null;
  }
}

const langToggle = document.querySelector('[data-lang-toggle]');
const langToggleButton = document.querySelector('[data-lang-toggle-button]');
if (langToggle && langToggleButton) {
  const closeLangMenu = () => {
    langToggle.classList.remove('open');
    langToggleButton.setAttribute('aria-expanded', 'false');
  };

  langToggleButton.addEventListener('click', (event) => {
    event.preventDefault();
    event.stopPropagation();
    const isOpen = langToggle.classList.toggle('open');
    langToggleButton.setAttribute('aria-expanded', isOpen ? 'true' : 'false');
  });

  document.addEventListener('click', (event) => {
    if (!langToggle.contains(event.target)) {
      closeLangMenu();
    }
  });
}

document.querySelectorAll('[data-lang]').forEach((button) => {
  button.addEventListener('click', () => {
    const supported = button.getAttribute('data-supported') === 'true';
    const url = button.getAttribute('data-url');
    if (!supported) {
      const message = button.getAttribute('data-unsupported') || 'Этот язык не поддерживается!';
      showToast(message);
      return;
    }
    if (url) {
      window.location.href = url;
    }
  });
});
function renderSearchResults(items, query) {
  if (!searchResults) return;
  searchResults.innerHTML = '';
  if (!query || !items.length) {
    searchResults.classList.remove('open');
    return;
  }
  items.slice(0, 6).forEach((item) => {
    const link = document.createElement('a');
    link.className = 'search-item';
    link.href = item.url;
    const title = document.createElement('div');
    title.className = 'search-item-title';
    title.textContent = item.title;
    const desc = document.createElement('div');
    desc.className = 'search-item-desc';
    desc.textContent = item.snippet;
    link.append(title, desc);
    searchResults.appendChild(link);
  });
  searchResults.classList.add('open');
}

if (searchInput) {
  searchInput.addEventListener('input', async (event) => {
    const value = event.target.value.trim().toLowerCase();
    if (!value) {
      renderSearchResults([], '');
      return;
    }
    const index = await loadSearchIndex();
    const results = index.filter((item) => {
      return item.title.toLowerCase().includes(value) || item.text.toLowerCase().includes(value);
    }).map((item) => ({
      title: item.title,
      url: item.url,
      snippet: item.text.slice(0, 140) + (item.text.length > 140 ? '...' : ''),
    }));
    renderSearchResults(results, value);
  });

  document.addEventListener('click', (event) => {
    if (!searchResults) return;
    if (!searchInput.contains(event.target) && !searchResults.contains(event.target)) {
      searchResults.classList.remove('open');
    }
  });
}

function initTabs() {
  document.querySelectorAll('[data-tabs]').forEach((tabs) => {
    const buttons = tabs.querySelectorAll('[data-tab-button]');
    const panels = tabs.querySelectorAll('[data-tab-panel]');
    if (!buttons.length || !panels.length) return;

    const activate = (index) => {
      buttons.forEach((btn, idx) => {
        btn.classList.toggle('active', idx === index);
      });
      panels.forEach((panel, idx) => {
        panel.classList.toggle('active', idx === index);
      });
    };

    buttons.forEach((btn, idx) => {
      btn.addEventListener('click', () => activate(idx));
    });

    activate(0);
  });
}

function initCopyButtons() {
  document.querySelectorAll('[data-copy]').forEach((button) => {
    button.addEventListener('click', () => {
      const target = button.closest('.qd-code');
      const code = target ? target.querySelector('code') : null;
      if (!code) return;
      navigator.clipboard.writeText(code.textContent || '').then(() => {
        const icon = button.querySelector('[data-copy-icon]');
        if (icon) {
          icon.textContent = 'check';
        }
        setTimeout(() => {
          if (icon) {
            icon.textContent = 'content_copy';
          }
        }, 1200);
      });
    });
  });
}

initTabs();
initCopyButtons();

function initLiveReload() {
  const buildInfoUrl = '/assets/qdocs-build.json';
  const lang = document.documentElement.getAttribute('lang') || '';
  const updateMessage = lang.toLowerCase().startsWith('ru')
    ? 'Доступно обновление. Перезагрузите страницу для отображения изменений.'
    : 'Update available. Reload the page to see changes.';
  let lastBuild = null;
  let notified = false;

  const check = async () => {
    try {
      const response = await fetch(buildInfoUrl, { cache: 'no-store' });
      if (!response.ok) return;
      const data = await response.json();
      if (!data || typeof data.build !== 'number') return;
      if (lastBuild === null) {
        lastBuild = data.build;
        return;
      }
      if (data.build !== lastBuild) {
        lastBuild = data.build;
        if (!notified) {
          showToastPersistent(updateMessage);
          notified = true;
        }
      }
    } catch {
      // ignore polling errors
    }
  };

  check();
  setInterval(check, 2500);
}

initLiveReload();
