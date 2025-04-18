/** @type {HTMLButtonElement | null}*/
const navButton = document.querySelector("nav button");
/** @type {HTMLElement | null}*/
const navigation = document.querySelector("nav");
/** @type {HTMLUListElement | null}*/
const navContent = document.querySelector("nav .nav-content");

document.querySelector("body")?.addEventListener("click", (event) => {
  if (!navContent) {
    throw new Error(".nav-content does not exist inside nav element");
  }

  const target = /** @type {HTMLElement}*/ (event.target);
  if (!isPartOfNavigation(target, 5)) {
    console.log("is not part of nav")
    navContent.ariaHidden = "true";
    return
  }

  console.log("is not nav button")
  if (target !== navButton) return;

  console.log("is nav button")
  navContent.ariaHidden = navContent?.ariaHidden === "true" ? "false" : "true";
});

/** 
 * Looks recursively upwards from the given parent 
 * for the navigation HTMLElement. Returns true if found
 * and false if not found.
 * If max depth is reached, search stops there.
 * @param {HTMLElement} element
 * @param {Number} maxDepth
 * @returns {boolean}
 * */
function isPartOfNavigation(element, maxDepth) {
  if (maxDepth <= 0) {
    return false;
  }
  if (element === navigation) {
    return true;
  }

  const parent = element.parentElement;
  if (!parent) {
    return false;
  }

  return isPartOfNavigation(element.parentElement, maxDepth - 1);
}
