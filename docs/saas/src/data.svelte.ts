// Sample workspace. Everything here is synthetic and labelled as such in the UI.
export type Kind = "Video" | "Short" | "Article" | "Change";
export type Status = "Drafting" | "In review" | "Ready" | "Published" | "Rejected";

export interface Line {
  at: number;
  text: string;
}
export interface Note {
  scope: string;
  at?: number;
  text: string;
  revision: number;
}
export interface DiffLine {
  kind: "same" | "add" | "del";
  text: string;
}
export interface Piece {
  id: string;
  title: string;
  kind: Kind;
  status: Status;
  revision: number;
  pipeline: string;
  when: string;
  art: number;
  seconds?: number;
  lines?: Line[];
  body?: string[];
  file?: string;
  why?: string;
  diff?: DiffLine[];
  notes: Note[];
}

export const pieces = $state<Piece[]>([
  {
    id: "later",
    title: "Why your brain loves “later”",
    kind: "Video",
    status: "In review",
    revision: 2,
    pipeline: "Mind Matters weekly",
    when: "Drafted 07:10",
    art: 0,
    seconds: 45,
    lines: [
      { at: 0, text: "Let’s start with a confession: this video was supposed to be finished last Tuesday." },
      { at: 7, text: "When a task feels boring or threatening, your brain looks for relief now." },
      { at: 15, text: "We picture our future selves almost like strangers. You get the relief; they get the task." },
      { at: 22, text: "A reward loses value with every day it waits." },
      { at: 30, text: "So shrink the first step to two minutes, and forgive the last delay." },
      { at: 38, text: "Start before you feel ready. The feeling comes after." },
    ],
    notes: [{ revision: 1, at: 2, scope: "Script", text: "Open on the confession line, the intro takes too long." }],
  },
  {
    id: "sleep",
    title: "What happens to your body while you sleep",
    kind: "Article",
    status: "In review",
    revision: 1,
    pipeline: "Mind Matters weekly",
    when: "Drafted 06:42",
    art: 1,
    body: [
      "You close your eyes around eleven. Nothing seems to happen for the next eight hours, and yet almost every system you have changes shift.",
      "In the first stage your muscles let go in small jerks. Breathing slows. If someone says your name now, you will insist you were awake.",
      "Deep sleep comes early in the night. Growth hormone rises, tissue repairs, and the brain becomes very hard to wake.",
      "The later hours belong to REM. The brain is almost as active as by day while the body stays still. Cut the night short and this is the part you lose.",
    ],
    notes: [],
  },
  {
    id: "titles",
    title: "Give 6 blog pages their own titles",
    kind: "Change",
    status: "In review",
    revision: 1,
    pipeline: "Site upkeep",
    when: "Drafted 05:30",
    art: 2,
    file: "src/layouts/Post.astro",
    why: "Six posts share the title “Blog”. Search results cannot tell them apart.",
    diff: [
      { kind: "same", text: "<head>" },
      { kind: "del", text: "  <title>Blog</title>" },
      { kind: "add", text: "  <title>{post.title} | Northwind</title>" },
      { kind: "add", text: "  <meta name=\"description\" content={post.summary} />" },
      { kind: "same", text: "</head>" },
    ],
    notes: [],
  },
  {
    id: "budget",
    title: "The 50/30/20 budget in 60 seconds",
    kind: "Short",
    status: "In review",
    revision: 1,
    pipeline: "Money basics",
    when: "Drafted yesterday",
    art: 3,
    seconds: 52,
    lines: [
      { at: 0, text: "Three numbers can run your whole budget." },
      { at: 8, text: "Half goes to needs: rent, food, transport." },
      { at: 22, text: "Thirty percent is for wants. Yes, really." },
      { at: 36, text: "The last twenty goes to savings, before you can miss it." },
    ],
    notes: [],
  },
  { id: "sky", title: "Why is the sky blue?", kind: "Short", status: "Drafting", revision: 1, pipeline: "Daily science shorts", when: "Started 09:12", art: 4, notes: [] },
  { id: "habit", title: "The loop behind every habit", kind: "Video", status: "Ready", revision: 3, pipeline: "Mind Matters weekly", when: "Goes out Tuesday 09:00", art: 5, seconds: 496, notes: [] },
  { id: "stress", title: "Good stress, bad stress", kind: "Article", status: "Published", revision: 2, pipeline: "Mind Matters weekly", when: "Published 15 December", art: 6, notes: [] },
  { id: "octopus", title: "An octopus has three hearts", kind: "Short", status: "Published", revision: 1, pipeline: "Daily science shorts", when: "Published 12 December", art: 7, seconds: 38, notes: [] },
]);

export const pipelines = $state([
  { id: "mind", name: "Mind Matters weekly", makes: "A video, then an article from it", source: "Knowledge base", when: "Tuesdays at 09:00", days: [1], on: true, next: "How memory edits itself" },
  { id: "science", name: "Daily science shorts", makes: "One short", source: "A written brief", when: "Weekdays at 07:00", days: [0, 1, 2, 3, 4], on: true, next: "Why is the sky blue?" },
  { id: "money", name: "Money basics", makes: "One short", source: "Search opportunities", when: "Mondays and Thursdays at 08:00", days: [0, 3], on: true, next: "What compound interest does" },
  { id: "site", name: "Site upkeep", makes: "Up to three fixes", source: "Audit findings", when: "Wednesdays at 05:30", days: [2], on: false, next: "Add alt text to product images" },
]);

export const models = ["ChatGPT", "Claude", "Gemini", "Perplexity"] as const;
export const prompts = [
  { text: "How do I stop procrastinating?", cited: [2, 1, 0, 1] },
  { text: "Best explainers on sleep stages", cited: [1, 1, 3, 2] },
  { text: "Simple budgeting rule for beginners", cited: [0, 0, 0, 2] },
  { text: "Is all stress bad for you?", cited: [0, 3, 0, 0] },
  { text: "How long does it take to form a habit?", cited: [0, 0, 0, 0] },
];

export const waiting = () => pieces.filter((p) => p.status === "In review");
export const clock = (s: number) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, "0")}`;
