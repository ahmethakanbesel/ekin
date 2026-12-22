import type { Deliverable, Integrations } from "@/api/client"
import { m } from "@/i18n"

const host = (url: string) => (URL.canParse(url) ? new URL(url).host : "")

/** Where publishing sends an output, in words. ready: false when there is nowhere yet. */
export function destination(kind: Deliverable["kind"], settings: Integrations | undefined): { text: string; ready?: boolean; pullRequest?: boolean } {
  const t = m.review
  if (kind === "video") {
    const yt = settings?.youtube
    if (!yt) return { text: t.publishYouTube }
    if (!yt.connected) return { text: t.publishNoChannel, ready: false }
    const privacy = yt.privacy ?? "private"
    const channel = yt.channelTitle ? t.publishChannel(yt.channelTitle, (m.values.privacy[privacy] ?? privacy).toLowerCase()) : t.publishYouTube
    return { text: privacy === "private" ? channel : `${channel} ${t.publishStaysPrivate}`, ready: true }
  }
  const change = kind === "change"
  if (!settings) return { text: change ? t.publishChange : t.publishBlog }
  const blog = settings.blog
  if (!blog) return { text: change ? t.publishNoRepo : t.publishNoBlog, ready: false }
  const pullRequest = blog.kind === "github" && blog.mode === "pull_request"
  const branch = blog.branch || "main"
  if (change) {
    const text = blog.kind === "github" && blog.repo ? (pullRequest ? t.publishChangePullRequest(blog.repo, branch) : t.publishChangeCommit(blog.repo, branch)) : blog.kind === "dir" && blog.dir ? t.publishChangeDir(blog.dir) : t.publishChange
    return { text, ready: true, pullRequest }
  }
  const parts = [blog.kind === "github" && blog.repo ? (pullRequest ? t.publishPullRequest(blog.repo, branch) : t.publishGitHub(blog.repo, branch)) : blog.kind === "dir" && blog.dir ? t.publishDir(blog.dir) : t.publishBlog]
  if (blog.draft) parts.push(t.publishDraft)
  const site = host(blog.siteUrl)
  if (site) parts.push(pullRequest ? t.publishSiteAfterMerge(site) : t.publishSite(site))
  return { text: parts.join(" "), ready: true, pullRequest }
}
