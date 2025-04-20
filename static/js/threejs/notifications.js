/** @type {HTMLElement | null} */
const notificationElement = document.querySelector(".threejs-notification");

/**
 * Sets the `.threejs-notification` element's inner text to the message
 * passed to the function. Clears the box when the message == ""
 * @param {string} message 
 */
export function setNotification(message) {
  if (!notificationElement) return;
  notificationElement.innerText = message;
}
