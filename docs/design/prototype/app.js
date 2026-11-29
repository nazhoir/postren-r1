(function () {
  var root = document.documentElement;
  var toggle = document.getElementById("themeToggle");
  var stored = null;
  try { stored = localStorage.getItem("prototype-theme"); } catch (e) { stored = null; }
  if (stored === "dark") root.classList.add("dark");

  if (toggle) {
    var sync = function () {
      var isDark = root.classList.contains("dark");
      toggle.textContent = isDark ? "Mode terang" : "Mode gelap";
      toggle.setAttribute("aria-label", isDark ? "Aktifkan mode terang" : "Aktifkan mode gelap");
    };
    sync();
    toggle.addEventListener("click", function () {
      root.classList.toggle("dark");
      try { localStorage.setItem("prototype-theme", root.classList.contains("dark") ? "dark" : "light"); } catch (e) {}
      sync();
    });
  }

  var box = document.getElementById("stateBox");
  if (box) {
    var buttons = document.querySelectorAll("[data-state]");
    Array.prototype.forEach.call(buttons, function (button) {
      button.addEventListener("click", function () {
        var kind = button.getAttribute("data-state");
        var message = document.body.getAttribute("data-" + kind) || "Tidak ada pesan tambahan.";
        box.setAttribute("data-kind", kind);
        box.textContent = message;
        box.hidden = false;
      });
    });
  }

  var feedback = document.getElementById("feedback");
  if (feedback) {
    var show = function (message) {
      feedback.textContent = message;
      feedback.hidden = false;
      feedback.scrollIntoView({ block: "nearest" });
    };
    var forms = document.querySelectorAll("form[data-confirm]");
    Array.prototype.forEach.call(forms, function (form) {
      form.addEventListener("submit", function (event) {
        event.preventDefault();
        show(form.getAttribute("data-confirm"));
      });
    });
    var actions = document.querySelectorAll("[data-confirm-action]");
    Array.prototype.forEach.call(actions, function (action) {
      action.addEventListener("click", function () {
        show(action.getAttribute("data-confirm-action"));
      });
    });
  }

  var menuButton = document.getElementById("menuButton");
  var mobileMenu = document.getElementById("mobileMenu");
  var closeMenu = document.getElementById("closeMenu");
  if (menuButton && mobileMenu) {
    var setMenu = function (open) {
      mobileMenu.hidden = !open;
      menuButton.setAttribute("aria-expanded", open ? "true" : "false");
      if (open && closeMenu) closeMenu.focus();
      if (!open) menuButton.focus();
    };
    menuButton.addEventListener("click", function () { setMenu(mobileMenu.hidden); });
    if (closeMenu) closeMenu.addEventListener("click", function () { setMenu(false); });
    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape" && !mobileMenu.hidden) setMenu(false);
    });
  }
})();
