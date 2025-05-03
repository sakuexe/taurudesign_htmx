const disableEnterpriseButton = document.querySelector(".buttons.enterprise > button:first-child");
const enableEnterpriseButton = document.querySelector(".buttons.enterprise > button:last-child");
/** @type {HTMLInputElement | null}*/
const isEnterprise = document.querySelector("input#is-enterprise");

disableEnterpriseButton?.addEventListener("click", () => {
  if (!isEnterprise) throw new Error("no enterprise checkbox found")
  isEnterprise.checked = false;
  console.log(isEnterprise)
})

enableEnterpriseButton?.addEventListener("click", () => {
  if (!isEnterprise) throw new Error("no enterprise checkbox found")
  isEnterprise.checked = true;
  console.log(isEnterprise)
})
