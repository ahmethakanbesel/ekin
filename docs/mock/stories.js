const $ = (s) => document.querySelector(s);
const icon = (name) =>
  '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
  icons[name] +
  "</svg>";
document
  .querySelectorAll("[data-icon]")
  .forEach((el) => el.insertAdjacentHTML("afterbegin", icon(el.dataset.icon)));
const states = {
  all: ["All stories"],
  review: ["Needs review", "circle-dot"],
  progress: ["In progress", "loader"],
  done: ["Done", "circle-check"],
  failed: ["Failed", "x"],
};
const stories = [
  [
    "How vector search works under the hood",
    "6:24",
    "Engineering deep dives",
    "review",
    "8 min ago",
  ],
  [
    "The hidden cost of slow page loads",
    "",
    "Growth insights",
    "review",
    "24 min ago",
  ],
  [
    "Building a scalable data pipeline from scratch",
    "8:12",
    "Engineering deep dives",
    "progress",
    "42 min ago",
  ],
  [
    "A practical guide to AI agents in production",
    "",
    "AI weekly",
    "review",
    "1 hr ago",
  ],
  [
    "Design systems that grow with your team",
    "4:38",
    "Design notes",
    "done",
    "2 hr ago",
  ],
  [
    "Why your API needs rate limiting",
    "",
    "Engineering deep dives",
    "done",
    "3 hr ago",
  ],
  [
    "Measuring the impact of AI search",
    "",
    "Growth insights",
    "progress",
    "4 hr ago",
  ],
  [
    "What makes a great onboarding flow?",
    "3:52",
    "Design notes",
    "failed",
    "Yesterday",
  ],
  [
    "From first draft to published article",
    "",
    "AI weekly",
    "done",
    "Yesterday",
  ],
].map(([title, duration, source, status, time], id) => ({
  title,
  duration,
  source,
  status,
  time,
  id,
  format: duration ? "Video" : "Article",
}));
let current = "all";
const search = $("#search"),
  format = $("#format"),
  feed = $("#feed"),
  detail = $("#detail"),
  request = $("#request");
function showStory(el, story) {
  const [label, symbol] = states[story.status];
  el.innerHTML =
    '<span class="cover"><canvas aria-hidden="true"></canvas>' +
    (story.duration
      ? '<span class="duration">' + story.duration + "</span>"
      : "") +
    '</span><span class="copy"><span class="state ' +
    story.status +
    '"><b>' +
    icon(symbol) +
    label +
    "</b>" +
    story.time +
    '</span><span class="title"></span><span class="meta">' +
    icon(story.format === "Video" ? "video" : "file-text") +
    story.format +
    "<i></i>" +
    story.source +
    "</span></span>";
  el.querySelector(".title").textContent = story.title;
  paint(el.querySelector("canvas"), story.id);
}
function render() {
  feed.replaceChildren();
  for (const story of stories) {
    if (
      (current !== "all" && story.status !== current) ||
      (format.value && story.format !== format.value) ||
      !story.title.toLowerCase().includes(search.value.trim().toLowerCase())
    )
      continue;
    const card = document.createElement("button");
    card.className = "card";
    showStory(card, story);
    card.onclick = () => {
      showStory($("article"), story);
      detail.showModal();
    };
    feed.append(card);
  }
  $("#empty").hidden = !!feed.childElementCount;
}
function choose(key) {
  current = key;
  for (const tab of $("#tabs").children) {
    const count = stories.filter(
      (s) => tab.value === "all" || s.status === tab.value,
    ).length;
    tab.querySelector("small").textContent = count;
    if (tab.value === "review") $("#pending").textContent = count;
    tab.setAttribute("aria-pressed", tab.value === key);
  }
  render();
}
for (const [key, [name]] of Object.entries(states)) {
  const tab = document.createElement("button");
  tab.innerHTML = name + "<small></small>";
  tab.value = key;
  tab.onclick = () => choose(key);
  $("#tabs").append(tab);
}
choose("all");
search.oninput = format.onchange = render;
function reset(key) {
  search.value = format.value = "";
  choose(key);
  document.body.classList.remove("open");
}
$("#empty button").onclick = $("[aria-current]").onclick = () => reset("all");
$("#notifications").onclick = () => reset("review");
document.querySelectorAll(".views button").forEach(
  (b, i, buttons) =>
    (b.onclick = () => {
      feed.classList.toggle("list", i === 1);
      buttons.forEach((el) => el.setAttribute("aria-pressed", el === b));
    }),
);
const mobile = matchMedia("(max-width:900px)");
document
  .querySelectorAll(".toggle")
  .forEach(
    (b) =>
      (b.onclick = () =>
        document.body.classList.toggle(mobile.matches ? "open" : "collapsed")),
  );
$("main").addEventListener("click", (e) => {
  if (!e.target.closest(".toggle")) document.body.classList.remove("open");
});
$("#find").onclick = () => {
  document.body.classList.remove("open");
  search.focus();
};
document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") document.body.classList.remove("open");
  if ((e.metaKey || e.ctrlKey) && e.key === "k" && !$("dialog[open]")) {
    e.preventDefault();
    $("#find").click();
  }
});
$("#create").onclick = () => request.showModal();
$("#draft button").onclick = () => request.close();
$("#draft").onsubmit = (e) => {
  e.preventDefault();
  const title = $("textarea").value.trim();
  if (!title) return;
  stories.unshift({
    title,
    id: stories.length,
    format: $("#draft select").value,
    status: "progress",
    source: "Manual request",
    time: "Just now",
  });
  request.close();
  e.target.reset();
  reset("all");
};
