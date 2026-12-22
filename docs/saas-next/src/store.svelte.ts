// A sample workspace. Everything here is synthetic; nothing calls the API.
export type Kind = "Video" | "Short" | "Article" | "Site fix";
export type Status = "drafting" | "review" | "scheduled" | "published" | "rejected";
export interface Note {
  scope: string;
  at?: number;
  text: string;
  rev: number;
}
export interface Piece {
  id: string;
  title: string;
  kind: Kind;
  status: Status;
  rev: number;
  pipeline: string;
  day: number;
  time: string;
  art: ArtName;
  secs?: number;
  lines?: { at: number; text: string }[];
  body?: string[];
  diff?: { k: " " | "+" | "-"; t: string }[];
  notes: Note[];
}
export type ArtName = "later" | "sleep" | "fix" | "budget" | "sky" | "habit" | "stress" | "octopus";

export const days = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"];
export const firstDate = 21;
export const today = 1;
export const scopes = ["Script", "Voice", "Visuals", "Music", "Metadata"];
export const stamp = (s: number) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
export const slot = (p: Piece) => `${days[p.day]} at ${p.time}`;
export const label = (p: Piece) => (p.secs ? `${p.kind} ${stamp(p.secs)}` : p.kind);

export const pieces = $state<Piece[]>([
  {
    id: "later", title: "Why your brain loves “later”", kind: "Video", status: "review", rev: 2, pipeline: "Mind Matters weekly", day: 2, time: "09:00", art: "later", secs: 45,
    lines: [
      { at: 0, text: "Let’s start with a confession: this video was supposed to be finished last Tuesday." },
      { at: 7, text: "When a task feels boring or threatening, your brain looks for relief now." },
      { at: 15, text: "We picture our future selves almost like strangers. You get the relief, they get the task." },
      { at: 24, text: "And a reward loses value with every day it waits." },
      { at: 31, text: "So shrink the first step to two minutes, and forgive the last delay." },
      { at: 38, text: "Start before you feel ready. The feeling comes after." },
    ],
    notes: [{ rev: 1, at: 2, scope: "Script", text: "Open on the confession. The intro takes too long." }],
  },
  {
    id: "sleep", title: "What your body does while you sleep", kind: "Article", status: "review", rev: 1, pipeline: "Mind Matters weekly", day: 3, time: "10:00", art: "sleep",
    body: [
      "Sleep looks like nothing from the outside. Inside, your brain moves through a loop of light, deep and dreaming sleep, and runs it four to six times a night.",
      "The first loops hold most of your deep sleep. This is when tissue repair peaks and your brain files away the day’s facts.",
      "Toward morning the balance shifts. Dreaming stretches longer, which is why a short night costs you dreams first.",
      "The practical part is dull and it works: keep one wake-up time, seven days a week, and let bedtime follow.",
    ],
    notes: [],
  },
  {
    id: "titles", title: "Give six blog pages their own titles", kind: "Site fix", status: "review", rev: 1, pipeline: "Site upkeep", day: 2, time: "14:00", art: "fix",
    diff: [
      { k: " ", t: "<head>" },
      { k: "-", t: "  <title>Blog</title>" },
      { k: "+", t: "  <title>{post.title} | Northwind</title>" },
      { k: "+", t: '  <meta name="description" content={post.summary} />' },
      { k: " ", t: "</head>" },
    ],
    notes: [],
  },
  {
    id: "budget", title: "The 50/30/20 budget in a minute", kind: "Short", status: "review", rev: 1, pipeline: "Money basics", day: 3, time: "08:00", art: "budget", secs: 52,
    lines: [
      { at: 0, text: "Three numbers can run your whole budget." },
      { at: 9, text: "Half goes to needs: rent, food, transport." },
      { at: 22, text: "Thirty percent is for wants. Yes, really." },
      { at: 36, text: "The last twenty goes to savings, before you can miss it." },
    ],
    notes: [],
  },
  { id: "sky", title: "Why is the sky blue?", kind: "Short", status: "drafting", rev: 1, pipeline: "Daily science shorts", day: 4, time: "07:00", art: "sky", secs: 41, lines: [{ at: 0, text: "Sunlight looks white, but it arrives as every colour at once." }, { at: 14, text: "Air scatters blue light far more than red." }, { at: 28, text: "So blue reaches your eyes from every direction." }], notes: [] },
  { id: "habit", title: "The loop behind every habit", kind: "Video", status: "scheduled", rev: 3, pipeline: "Mind Matters weekly", day: 4, time: "09:00", art: "habit", secs: 496, notes: [] },
  { id: "stress", title: "Good stress, bad stress", kind: "Article", status: "published", rev: 2, pipeline: "Mind Matters weekly", day: 0, time: "09:00", art: "stress", notes: [] },
  { id: "octopus", title: "An octopus has three hearts", kind: "Short", status: "published", rev: 1, pipeline: "Daily science shorts", day: 1, time: "07:00", art: "octopus", secs: 38, notes: [] },
]);

export const pipelines = $state([
  { id: "mind", name: "Mind Matters weekly", makes: "A video, then an article from it", source: "Knowledge base", days: [2], time: "09:00", on: true, running: false, next: "How memory edits itself" },
  { id: "science", name: "Daily science shorts", makes: "One short", source: "A written brief", days: [0, 1, 2, 3, 4], time: "07:00", on: true, running: false, next: "Do plants sleep?" },
  { id: "money", name: "Money basics", makes: "One short", source: "Search opportunities", days: [0, 3], time: "08:00", on: true, running: false, next: "What compound interest does" },
  { id: "upkeep", name: "Site upkeep", makes: "Up to three site fixes", source: "Audit findings", days: [2], time: "05:30", on: false, running: false, next: "Add alt text to product images" },
]);

export const findings = $state([
  { id: "f1", text: "Twelve posts have no meta description", where: "/blog", level: "High", picked: false, claimed: false },
  { id: "f2", text: "Two internal links lead to missing pages", where: "/guides/sleep", level: "High", picked: false, claimed: false },
  { id: "f3", text: "The pricing page has two h1 headings", where: "/pricing", level: "Medium", picked: false, claimed: false },
  { id: "f4", text: "robots.txt keeps PerplexityBot out", where: "/robots.txt", level: "Medium", picked: false, claimed: false },
  { id: "f5", text: "Four pages are missing from the sitemap", where: "/sitemap.xml", level: "Low", picked: false, claimed: false },
]);

export const models = ["ChatGPT", "Claude", "Gemini", "Perplexity"];
/** Rank of the brand in each model's answer; 0 means it was not mentioned. */
export const prompts = [
  { ask: "How do I stop procrastinating?", rank: [2, 1, 0, 1], others: ["Calm Desk", "Focusly"], cites: "/blog/why-later" },
  { ask: "Best explainers on sleep stages", rank: [1, 1, 3, 2], others: ["SleepWise", "Restful"], cites: "/blog/sleep-loops" },
  { ask: "Simple budgeting rule for beginners", rank: [0, 0, 0, 2], others: ["PocketPlan", "Coinwise"], cites: "/blog/50-30-20" },
  { ask: "Is all stress bad for you?", rank: [0, 3, 0, 0], others: ["Calm Desk", "Restful"], cites: "/blog/good-stress" },
  { ask: "How long does it take to form a habit?", rank: [0, 0, 0, 0], others: ["Focusly", "Calm Desk"], cites: "" },
];

/** Daily search clicks for one page: 28 days before the change went live, 28 after. */
export const clicks = Array.from({ length: 56 }, (_, i) => {
  const wave = Math.sin(i * 0.9) * 3 + Math.sin(i * 2.3) * 2.2;
  return Math.round(22 + wave + (i > 28 ? 21 * (1 - Math.exp(-(i - 28) / 9)) : 0));
});

export const ui = $state({ current: "later", approvals: 0, site: "" });
export const waiting = () => pieces.filter((p) => p.status === "review");
export const find = (id: string) => pieces.find((p) => p.id === id);

export interface Toast {
  id: number;
  text: string;
  action?: string;
  run?: () => void;
}
export const toasts = $state<Toast[]>([]);
let seq = 0;
export function toast(text: string, action?: string, run?: () => void) {
  const id = ++seq;
  toasts.push({ id, text, action, run });
  if (toasts.length > 3) toasts.shift();
  setTimeout(() => dismiss(id), 6500);
}
export function dismiss(id: number) {
  const i = toasts.findIndex((t) => t.id === id);
  if (i >= 0) toasts.splice(i, 1);
}

/** Moves on to the piece that took this one's place in the queue. */
function decide(p: Piece, status: Status, text: string) {
  const at = waiting().indexOf(p);
  p.status = status;
  const left = waiting();
  ui.current = (left[at] ?? left[0])?.id ?? p.id;
  toast(text, "Undo", () => {
    p.status = "review";
    ui.current = p.id;
  });
}
export function approve(p: Piece) {
  ui.approvals++;
  decide(p, "scheduled", p.kind === "Site fix" ? "Approved. The pull request opens " + slot(p) : `Approved. Goes out ${slot(p)}`);
}
export const reject = (p: Piece) => decide(p, "rejected", "Rejected. It will not go out");

export function sendBack(p: Piece, scope: string, text: string, at?: number) {
  const index = waiting().indexOf(p);
  p.notes.push({ rev: p.rev, scope, text, at });
  p.rev++;
  p.status = "drafting";
  const left = waiting();
  ui.current = (left[index] ?? left[0])?.id ?? p.id;
  toast(`Ekin is writing revision ${p.rev}`);
  finish(p, 7000);
}
export function finish(p: Piece, after: number) {
  setTimeout(() => {
    p.status = "review";
    toast(`Revision ${p.rev} of ${p.title} is ready`, "Review", () => (ui.current = p.id));
  }, after);
}
export function draft(title: string, kind: Kind, pipeline = "Your request") {
  const arts: ArtName[] = ["sky", "stress", "habit", "octopus"];
  const day = Math.min(6, today + 2 + (pieces.length % 3));
  const base: Piece = { id: `n${++seq}`, title, kind, status: "drafting", rev: 1, pipeline, day, time: "11:00", art: kind === "Site fix" ? "fix" : arts[seq % 4]!, notes: [] };
  if (kind === "Article") base.body = ["This is where the first draft appears. In the real product it is written from your brief and the documents you referenced."];
  else if (kind === "Site fix") base.diff = [{ k: " ", t: "<main>" }, { k: "-", t: '  <a href="/guides/naps">Naps</a>' }, { k: "+", t: '  <a href="/guides/sleep/naps">Naps</a>' }, { k: " ", t: "</main>" }];
  else Object.assign(base, { secs: 30, lines: [{ at: 0, text: "This is where the narration of your first draft appears." }, { at: 12, text: "Each line can be played, commented on and sent back." }] });
  pieces.push(base);
  finish(pieces.at(-1)!, 8000);
}
