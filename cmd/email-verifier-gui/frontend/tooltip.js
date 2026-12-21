// Shows the data-tip text of whatever the pointer or keyboard focus is on.
{
  const GAP = 8;
  const tooltip = document.getElementById("tooltip");
  let owner = null;

  const hide = () => {
    owner?.removeAttribute("aria-describedby");
    owner = null;
    tooltip.hidden = true;
  };

  const place = () => {
    const target = owner.getBoundingClientRect();
    const box = tooltip.getBoundingClientRect();
    const isRoomBelow = target.bottom + GAP + box.height <= innerHeight;
    const left = Math.min(target.left, innerWidth - box.width - GAP);
    tooltip.style.left = `${Math.max(GAP, left)}px`;
    tooltip.style.top = `${isRoomBelow ? target.bottom + GAP : target.top - GAP - box.height}px`;
  };

  const show = ({ target }) => {
    const next = target.closest?.("[data-tip]");
    if (next === owner) return;
    hide();
    if (!next) return;
    owner = next;
    owner.setAttribute("aria-describedby", "tooltip");
    tooltip.textContent = owner.dataset.tip;
    tooltip.hidden = false;
    place();
  };

  document.addEventListener("pointerover", show);
  document.addEventListener("focusin", show);
  document.addEventListener("focusout", hide);
  document.documentElement.addEventListener("pointerleave", hide);
  document.addEventListener("scroll", hide, true);
  document.addEventListener("keydown", ({ key }) => { if (key === "Escape") hide(); });
}
