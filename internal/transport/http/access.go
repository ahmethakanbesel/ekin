package httptransport

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/ahmethakanbesel/ekin/internal/apperror"
	identitydomain "github.com/ahmethakanbesel/ekin/internal/domain/identity/v1"
	"github.com/ahmethakanbesel/ekin/internal/gen"
	identitysvc "github.com/ahmethakanbesel/ekin/internal/service/identity/v1"
	"github.com/ahmethakanbesel/ekin/internal/transport/http/principal"
)

// workspaceActions maps every operation under /workspaces/{workspaceId}
// to the action it needs. An operation missing here is refused (and a
// test fails), so a new endpoint cannot ship unguarded.
var workspaceActions = map[string]identitydomain.Action{
	"GetWorkspace":    identitydomain.ActionView,
	"UpdateWorkspace": identitydomain.ActionManage,

	"ListMembers":      identitydomain.ActionView,
	"ChangeMemberRole": identitydomain.ActionManage,
	// Leaving is open to every member; removing others is checked by
	// the domain (Membership.CheckRemoval).
	"RemoveMember":     identitydomain.ActionView,
	"ListInvitations":  identitydomain.ActionManage,
	"CreateInvitation": identitydomain.ActionManage,
	"RevokeInvitation": identitydomain.ActionManage,

	"ListDocuments":       identitydomain.ActionView,
	"GetDocument":         identitydomain.ActionView,
	"ListDocumentPages":   identitydomain.ActionView,
	"GetDocumentFile":     identitydomain.ActionView,
	"GetDocumentContents": identitydomain.ActionView,
	"UploadDocument":      identitydomain.ActionEdit,
	"UpdateDocument":      identitydomain.ActionEdit,
	"DeleteDocument":      identitydomain.ActionEdit,
	"RetryDocument":       identitydomain.ActionEdit,

	"ListLibraryAssets":      identitydomain.ActionView,
	"GetLibraryAsset":        identitydomain.ActionView,
	"ListLibraryAssetUsages": identitydomain.ActionView,
	"GetLibrarySettings":     identitydomain.ActionView,
	"SaveLibrarySettings":    identitydomain.ActionManage,
	"ListRevisionMedia":      identitydomain.ActionView,
	"SaveRevisionMedia":      identitydomain.ActionEdit,
	"UploadLibraryAsset":     identitydomain.ActionEdit,
	"UpdateLibraryAsset":     identitydomain.ActionEdit,
	"DeleteLibraryAsset":     identitydomain.ActionEdit,
	"RetryLibraryAsset":      identitydomain.ActionEdit,

	"ListTemplates":     identitydomain.ActionView,
	"GetTemplate":       identitydomain.ActionView,
	"CreateTemplate":    identitydomain.ActionEdit,
	"UpdateTemplate":    identitydomain.ActionEdit,
	"DeleteTemplate":    identitydomain.ActionEdit,
	"DuplicateTemplate": identitydomain.ActionEdit,
	"GenerateTemplate":  identitydomain.ActionEdit,

	"GetWorkspaceProduction":  identitydomain.ActionView,
	"SaveWorkspaceProduction": identitydomain.ActionManage,

	"GetVoiceSettings":     identitydomain.ActionView,
	"SaveVoiceSettings":    identitydomain.ActionManage,
	"PreviewVoice":         identitydomain.ActionEdit,
	"GetElevenLabsAccount": identitydomain.ActionEdit,
	"GetVoicePreview":      identitydomain.ActionView,

	"GetSEOProfile":        identitydomain.ActionView,
	"ListOpportunities":    identitydomain.ActionView,
	"SaveSEOProfile":       identitydomain.ActionManage,
	"GetWalletSettings":    identitydomain.ActionManage,
	"SaveWalletSettings":   identitydomain.ActionManage,
	"GetOpenSEOStatus":     identitydomain.ActionManage,
	"ImportOpportunities":  identitydomain.ActionEdit,
	"RefreshOpportunities": identitydomain.ActionEdit,
	"UpdateOpportunity":    identitydomain.ActionEdit,

	"GetSite":           identitydomain.ActionView,
	"SaveSite":          identitydomain.ActionManage,
	"ListSiteCrawls":    identitydomain.ActionView,
	"CrawlSite":         identitydomain.ActionEdit,
	"ListSitePages":     identitydomain.ActionView,
	"ListSiteFindings":  identitydomain.ActionView,
	"UpdateSiteFinding": identitydomain.ActionEdit,
	"RequestChange":     identitydomain.ActionEdit,
	// Competitors: owners choose them; editors check them now.
	"ListCompetitors":       identitydomain.ActionView,
	"AddCompetitor":         identitydomain.ActionManage,
	"RemoveCompetitor":      identitydomain.ActionManage,
	"CheckCompetitor":       identitydomain.ActionEdit,
	"ListCompetitorChanges": identitydomain.ActionView,
	// Search Console: owners connect it; everyone reads the figures.
	"GetSearchConsole":            identitydomain.ActionView,
	"ConnectSearchConsole":        identitydomain.ActionManage,
	"ChooseSearchConsoleProperty": identitydomain.ActionManage,
	"DisconnectSearchConsole":     identitydomain.ActionManage,
	"ListSearchConsoleProperties": identitydomain.ActionManage,
	"SyncSearchConsole":           identitydomain.ActionEdit,
	"GetSearchOverview":           identitydomain.ActionView,
	"GetStorySearch":              identitydomain.ActionView,
	"GetStoryConversions":         identitydomain.ActionView,
	// PostHog: owners connect it; everyone reads the figures.
	"GetPostHog":            identitydomain.ActionView,
	"SavePostHog":           identitydomain.ActionManage,
	"DisconnectPostHog":     identitydomain.ActionManage,
	"SyncPostHog":           identitydomain.ActionEdit,
	"GetConversionOverview": identitydomain.ActionView,
	// AI visibility: owners set the brand, models and cap; editors run it.
	"GetVisibility":          identitydomain.ActionView,
	"SaveVisibility":         identitydomain.ActionManage,
	"AddVisibilityPrompt":    identitydomain.ActionEdit,
	"DraftVisibilityPrompts": identitydomain.ActionEdit,
	"UpdateVisibilityPrompt": identitydomain.ActionEdit,
	"DeleteVisibilityPrompt": identitydomain.ActionEdit,
	"StartVisibilityRun":     identitydomain.ActionEdit,
	"GetVisibilityReport":    identitydomain.ActionView,

	"GetIntegrations":   identitydomain.ActionView,
	"ConnectYouTube":    identitydomain.ActionManage,
	"UpdateYouTube":     identitydomain.ActionManage,
	"DisconnectYouTube": identitydomain.ActionManage,
	"SaveBlog":          identitydomain.ActionManage,
	"DetectBlogImage":   identitydomain.ActionManage,
	"DeleteBlog":        identitydomain.ActionManage,

	"ListNotifications":      identitydomain.ActionView,
	"ListStories":            identitydomain.ActionView,
	"GetStory":               identitydomain.ActionView,
	"ListRevisions":          identitydomain.ActionView,
	"AnnotateRevision":       identitydomain.ActionEdit,
	"PickThumbnail":          identitydomain.ActionEdit,
	"EditThumbnail":          identitydomain.ActionEdit,
	"CreateStories":          identitydomain.ActionEdit,
	"DeleteStory":            identitydomain.ActionEdit,
	"ApproveDeliverable":     identitydomain.ActionEdit,
	"RequestChanges":         identitydomain.ActionEdit,
	"GetDeliverableContent":  identitydomain.ActionView,
	"EditDeliverableContent": identitydomain.ActionEdit,
	"RejectDeliverable":      identitydomain.ActionEdit,
	"RetryDeliverable":       identitydomain.ActionEdit,
	"PublishDeliverable":     identitydomain.ActionEdit,
	"ListMoments":            identitydomain.ActionView,
	"ScanMoments":            identitydomain.ActionEdit,
	"AddMoment":              identitydomain.ActionEdit,
	"AdjustMoment":           identitydomain.ActionEdit,
	"DiscardMoment":          identitydomain.ActionEdit,
	"MakeShorts":             identitydomain.ActionEdit,

	"ListPipelines":    identitydomain.ActionView,
	"GetPipeline":      identitydomain.ActionView,
	"CreatePipeline":   identitydomain.ActionEdit,
	"RedefinePipeline": identitydomain.ActionEdit,
	"DeletePipeline":   identitydomain.ActionEdit,
	"PausePipeline":    identitydomain.ActionEdit,
	"ResumePipeline":   identitydomain.ActionEdit,
	"RunPipeline":      identitydomain.ActionEdit,
	"ListUpcomingRuns": identitydomain.ActionView,

	"ListJobs":  identitydomain.ActionView,
	"GetJob":    identitydomain.ActionView,
	"CancelJob": identitydomain.ActionEdit,
}

// authenticate is the strict-server middleware that enforces the spec's
// security: operations marked `security: []` pass through; every other
// one needs a live session, and workspace operations also need a
// membership whose role allows the operation's action.
func authenticate(identity *identitysvc.Service) gen.StrictMiddlewareFunc {
	return func(next gen.StrictHandlerFunc, operation string) gen.StrictHandlerFunc {
		return func(ctx context.Context, w http.ResponseWriter, r *http.Request, req any) (any, error) {
			// The generated wrapper sets SessionScopes only on operations
			// whose spec requires the session scheme.
			if ctx.Value(gen.SessionScopes) == nil {
				return next(ctx, w, r, req)
			}
			cookie, err := r.Cookie(principal.CookieName)
			if err != nil {
				return nil, apperror.New(apperror.Unauthenticated, "not signed in")
			}
			user, session, err := identity.Authenticate(ctx, cookie.Value)
			if err != nil {
				return nil, err
			}
			p := principal.Principal{User: user, Session: session}
			if raw := r.PathValue("workspaceId"); raw != "" {
				action, ok := workspaceActions[operation]
				if !ok {
					return nil, apperror.New(apperror.InternalError, "operation "+operation+" has no access rule")
				}
				workspaceID, err := uuid.Parse(raw)
				if err != nil {
					return nil, apperror.Wrap(apperror.BadRequest, err, "invalid workspace id")
				}
				if p.Membership, err = identity.Authorize(ctx, user.ID(), workspaceID, action); err != nil {
					return nil, err
				}
			}
			return next(principal.With(ctx, p), w, r, req)
		}
	}
}
