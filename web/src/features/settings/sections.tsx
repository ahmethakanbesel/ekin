import { PostHogCard } from "@/features/seo/posthog-card"
import { WalletCard } from "@/features/seo/wallet-card"
import { LibrarySettingsCard } from "@/features/library/settings-card"
import { OpenSeoCard } from "@/features/seo/openseo-card"
import { SeoProfileCard } from "@/features/seo/profile-card"
import { SiteCard } from "@/features/site/site-card"
import { useCan } from "@/features/workspaces/context"
import { SettingsSectionHeader } from "./settings-page"

// Sections whose cards carry their own read-only notes.

/** Settings › Library: what the library keeps from finished drafts. */
export function LibrarySection() {
  return (
    <div className="max-w-3xl">
      <SettingsSectionHeader section="library" />
      <LibrarySettingsCard />
    </div>
  )
}

/** Settings › SEO: the OpenSEO connection (owners) and the site profile research uses. */
export function SeoSection() {
  const canManage = useCan("manage")
  return (
    <div className="max-w-3xl">
      <SettingsSectionHeader section="seo" />
      <div className="grid gap-6">
        {canManage ? <OpenSeoCard /> : null}
        {canManage ? <WalletCard /> : null}
        {canManage ? <PostHogCard /> : null}
        <SeoProfileCard />
      </div>
    </div>
  )
}

/** Settings › Site: the website Ekin crawls and audits. */
export function SiteSection() {
  return (
    <div className="max-w-3xl">
      <SettingsSectionHeader section="site" />
      <SiteCard />
    </div>
  )
}
