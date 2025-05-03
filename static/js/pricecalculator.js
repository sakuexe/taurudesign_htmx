// enterprise toggle
const disableEnterpriseButton = document.querySelector(".buttons.enterprise > button:first-child");
const enableEnterpriseButton = document.querySelector(".buttons.enterprise > button:last-child");
/** @type {HTMLInputElement | null}*/
const isEnterprise = document.querySelector("input#is-enterprise");

// alv toggle
const enableAlvButton = document.querySelector(".buttons.alv > button:first-child");
const disableAlvButton = document.querySelector(".buttons.alv > button:last-child");
/** @type {HTMLInputElement | null}*/
const alvIncluded = document.querySelector("input#alv-included");

disableEnterpriseButton?.addEventListener("click", () => {
  if (!isEnterprise) throw new Error("no enterprise checkbox found")
  if (!isEnterprise.checked) return;

  isEnterprise.checked = false;
  triggerChangeEvent(isEnterprise);

  // styling
  disableEnterpriseButton.classList.add("active");
  enableEnterpriseButton?.classList.remove("active");
})

enableEnterpriseButton?.addEventListener("click", () => {
  if (!isEnterprise) throw new Error("no enterprise checkbox found")
  if (isEnterprise.checked) return;

  isEnterprise.checked = true;
  triggerChangeEvent(isEnterprise);

  // styling
  enableEnterpriseButton.classList.add("active");
  disableEnterpriseButton?.classList.remove("active");
})

disableAlvButton?.addEventListener("click", () => {
  if (!alvIncluded) throw new Error("no alv-included checkbox found")
  if (!alvIncluded.checked) return;

  alvIncluded.checked = false;
  triggerChangeEvent(alvIncluded);

  // styling
  enableAlvButton?.classList.remove("active");
  disableAlvButton.classList.add("active");
})

enableAlvButton?.addEventListener("click", () => {
  if (!alvIncluded) throw new Error("no alv-included checkbox found")
  if (alvIncluded.checked) return;

  alvIncluded.checked = true;
  triggerChangeEvent(alvIncluded);

  // styling
  enableAlvButton.classList.add("active");
  disableAlvButton?.classList.remove("active");
})

/** @param {HTMLInputElement} element */
function triggerChangeEvent(element) {
  const event = new Event('change', { bubbles: true });
  element?.dispatchEvent(event);
}
