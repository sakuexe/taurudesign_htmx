document.body.addEventListener('htmx:configRequest', function(event) {
  /** 
   * @param {string} name
   * @returns {string}
  */
  const getCookie = (name) => {
    const value = `; ${document.cookie}`;
    const parts = value.split(`; ${name}=`);

    if (parts.length === 2) {
      return parts.pop()?.split(';').shift() ?? "";
    }
    else return ""
  };

  // Example: get a cookie named 'mycookie'
  const cookieValue = getCookie('csrftoken');

  // Add it to the headers
  if (cookieValue) {
    event.detail.headers['X-Csrf-Token'] = cookieValue;
  }
});
