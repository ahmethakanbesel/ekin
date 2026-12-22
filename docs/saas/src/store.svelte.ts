import { prefersReducedMotion } from "svelte/motion";
import { pieces, type Note, type Piece, type Status } from "./data.svelte";

export const ms = (n: number) => (prefersReducedMotion.current ? 0 : n);

export const site = $state({ host: "northwind.example" });

export interface Toast {
  id: number;
  text: string;
  undo?: () => void;
}
export const toasts = $state<Toast[]>([]);
let next = 0;
export function dismiss(id: number) {
  const i = toasts.findIndex((t) => t.id === id);
  if (i >= 0) toasts.splice(i, 1);
}
export function toast(text: string, undo?: () => void) {
  const id = next++;
  if (toasts.length > 2) toasts.shift();
  toasts.push({ id, text, undo });
  setTimeout(() => dismiss(id), 6000);
}

const done: Record<Piece["kind"], string> = {
  Video: "Goes out Tuesday 09:00",
  Short: "Goes out tomorrow 07:00",
  Article: "Goes out Tuesday 09:00",
  Change: "Opening a pull request",
};

export function decide(piece: Piece, status: Extract<Status, "Ready" | "Rejected">) {
  const before = { status: piece.status, when: piece.when };
  piece.status = status;
  piece.when = status === "Ready" ? done[piece.kind] : "Rejected just now";
  toast(`${status === "Ready" ? "Approved" : "Rejected"}: ${piece.title}`, () => Object.assign(piece, before));
}

/** Feedback returns the piece to the agent. The sketch hands back a new revision after a few seconds. */
export function sendBack(piece: Piece, note: Omit<Note, "revision">) {
  piece.notes.push({ ...note, revision: piece.revision });
  piece.revision++;
  piece.status = "Drafting";
  piece.when = `Writing revision ${piece.revision}`;
  toast(`The agent is writing revision ${piece.revision}`);
  setTimeout(() => {
    if (piece.status !== "Drafting") return;
    piece.status = "In review";
    piece.when = "Drafted just now";
    toast(`Revision ${piece.revision} is ready for review`);
  }, 7000);
}

export function request(title: string, kind: Piece["kind"]) {
  pieces.push({ id: `r${Date.now()}`, title, kind, status: "Drafting", revision: 1, pipeline: "Your request", when: "Started just now", art: kind === "Article" ? 6 : 5, notes: [] });
  toast("The agent has started a first draft");
}
