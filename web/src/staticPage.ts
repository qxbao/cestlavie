// The contents list of the standalone pages marks the section being read: the last one whose top has passed a line
// a third down the screen.
const links = [...document.querySelectorAll<HTMLAnchorElement>(".toc a")];
const sections = links
  .map((link) => document.getElementById(decodeURIComponent(link.hash.slice(1))))
  .filter((section): section is HTMLElement => section !== null);

let frame = 0;
function mark() {
  frame = 0;
  const line = window.innerHeight / 3;
  let current = sections[0];
  for (const section of sections) if (section.getBoundingClientRect().top <= line) current = section;
  // At the very bottom the last section is the one being read, however short it is.
  if (window.innerHeight + window.scrollY >= document.documentElement.scrollHeight - 2) current = sections.at(-1);
  for (const link of links) link.setAttribute("aria-current", String(link.hash === `#${current?.id}`));
}
window.addEventListener("scroll", () => { if (!frame) frame = requestAnimationFrame(mark); }, { passive: true });
mark();
