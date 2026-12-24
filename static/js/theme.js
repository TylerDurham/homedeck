// Theme switcher for Catppuccin themes
(function() {
  const THEME_KEY = 'homedeck-theme';
  const html = document.documentElement;
  const select = document.getElementById('theme-select');

  // Load saved theme or default to mocha
  const savedTheme = localStorage.getItem(THEME_KEY) || 'mocha';
  setTheme(savedTheme);

  // Handle theme change
  if (select) {
    select.value = savedTheme;
    select.addEventListener('change', function() {
      const theme = this.value;
      setTheme(theme);
      localStorage.setItem(THEME_KEY, theme);
    });
  }

  function setTheme(theme) {
    html.setAttribute('data-theme', theme);
  }
})();