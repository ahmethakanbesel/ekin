import type { BlogInput, BlogTarget } from "@/api/client"
import { m } from "@/i18n"
import type { Errors } from "@/lib/form.svelte"

export const KINDS: BlogInput["kind"][] = ["github", "dir"]
export const MODES: NonNullable<BlogInput["mode"]>[] = ["commit", "pull_request"]
export const DEFAULT_PATH = "/{locale}blog/{slug}/"
export const DEFAULT_LOCALE = "en"

export function blogValues(b: BlogTarget | undefined) {
  return {
    kind: b?.kind ?? "github",
    repo: b?.repo ?? "",
    branch: b?.branch || "main",
    mode: b?.mode ?? "commit",
    token: "",
    dir: b?.dir ?? "",
    contentDir: b?.contentDir ?? "",
    publicDir: b?.publicDir ?? "",
    siteUrl: b?.siteUrl ?? "",
    pathTemplate: b?.pathTemplate || DEFAULT_PATH,
    defaultLocale: b?.defaultLocale || DEFAULT_LOCALE,
    author: b?.author ?? "",
    draft: b?.draft ?? false,
    imageOn: !!b?.image,
    imageField: b?.image?.field ?? "",
    imageAltField: b?.image?.altField ?? "",
    imageCreditField: b?.image?.creditField ?? "",
    imageFile: b?.image?.file ?? "",
    imageValue: b?.image?.value ?? "",
  }
}
export type BlogValues = ReturnType<typeof blogValues>

export function toBlogInput(v: BlogValues): BlogInput {
  const alt = v.imageAltField.trim()
  const credit = v.imageCreditField.trim()
  const token = v.token.trim()
  return {
    kind: v.kind,
    contentDir: v.contentDir.trim(),
    publicDir: v.publicDir.trim(),
    siteUrl: v.siteUrl.trim(),
    pathTemplate: v.pathTemplate.trim(),
    defaultLocale: v.defaultLocale.trim(),
    author: v.author.trim(),
    draft: v.draft,
    image: v.imageOn ? { field: v.imageField.trim(), ...(alt ? { altField: alt } : {}), ...(credit ? { creditField: credit } : {}), file: v.imageFile.trim(), value: v.imageValue.trim() } : undefined,
    ...(v.kind === "dir" ? { dir: v.dir.trim() } : { repo: v.repo.trim(), branch: v.branch.trim(), mode: v.mode, ...(token ? { token } : {}) }),
  }
}

export function validateBlog(v: BlogValues, hasToken: boolean): Errors {
  const t = m.blog.validation
  const outside = (s: string) => (s.split("/").includes("..") ? t.outside : undefined)
  const github = v.kind === "github"
  return {
    repo: github && !/^[A-Za-z0-9_.-]+\/[A-Za-z0-9_.-]+$/.test(v.repo.trim()) ? t.repo : undefined,
    token: github && !hasToken && !v.token.trim() ? t.token : undefined,
    dir: !github && !v.dir.trim().startsWith("/") ? t.dir : undefined,
    contentDir: v.contentDir.trim() ? outside(v.contentDir) : t.contentDir,
    publicDir: outside(v.publicDir),
    siteUrl: v.siteUrl.trim() && !/^https?:\/\//.test(v.siteUrl.trim()) ? t.siteUrl : undefined,
    pathTemplate: v.pathTemplate.trim() && !v.pathTemplate.includes("{slug}") ? t.template : undefined,
    ...(v.imageOn
      ? {
          imageField: /^[A-Za-z_][\w-]*(\.[A-Za-z_][\w-]*)*$/.test(v.imageField.trim()) ? undefined : t.imageField,
          imageFile: v.imageFile.includes("{slug}") && v.imageFile.includes("{ext}") ? outside(v.imageFile) : t.imageFile,
          imageValue: v.imageValue.trim() ? undefined : t.imageValue,
        }
      : {}),
  }
}

export function exampleUrl(siteUrl: string, template: string, locale: string): string {
  return siteUrl.trim().replace(/\/+$/, "") + (template.trim() || DEFAULT_PATH).replaceAll("{locale}", locale).replaceAll("{slug}", "my-post")
}
