const loginForm = document.querySelector('form[hx-post="/login"]');
const redirect = new URLSearchParams(window.location.search).get('redirect') ?? '';

// add the query param of the page that will be navigated to
// when the login is successful
loginForm?.addEventListener('htmx:configRequest', function (event) {
  event.detail.parameters.redirect = redirect;
});
