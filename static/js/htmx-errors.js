document.addEventListener("DOMContentLoaded", (event) => {
  const allowedStatusCodes = [422, 401, 503];
  
  document.body.addEventListener('htmx:beforeSwap', function(evt) {
    if (allowedStatusCodes.includes(evt.detail.xhr.status)) {
      // allow some responses to swap as we are using this as a signal that
      // a form was submitted with bad data and want to rerender with the
      // errors
      //
      // set isError to false to avoid error logging in console
      evt.detail.shouldSwap = true;
      evt.detail.isError = false;
    }
  });
})
