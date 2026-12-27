package api

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/dv1x3r/amazing-core/data"
	"github.com/dv1x3r/amazing-core/internal/api/middleware"
	"github.com/dv1x3r/amazing-core/internal/api/routes"
	"github.com/dv1x3r/amazing-core/internal/config"
	"github.com/dv1x3r/amazing-core/internal/lib/db"
	"github.com/dv1x3r/amazing-core/internal/lib/wrap"
	"github.com/dv1x3r/amazing-core/web"

	"github.com/dv1x3r/w2go/w2"
	"github.com/dv1x3r/w2go/w2explorer"
	"github.com/dv1x3r/w2go/w2lib"
	"golang.org/x/time/rate"
)

type HandlerFunc func(http.ResponseWriter, *http.Request) error

type Server struct {
	logger *slog.Logger
	server *http.Server
}

func NewServer(logger *slog.Logger, handler *routes.Handler, store db.Store) *Server {
	router := http.NewServeMux()

	// The same limit per IP as the game LOGIN, against password guessing.
	loginLimiter := middleware.RateLimiter(rate.Every(time.Second), 5, 10*time.Minute)

	router.HandleFunc("GET /{$}", errorHandler(handler.GetDashboard))
	router.Handle("POST /login", loginLimiter(errorHandler(handler.PostLogin)))
	router.HandleFunc("POST /logout", errorHandler(handler.PostLogout))

	// The Unity 3 client names a cached file by the address after "get/"
	// without it the name is broken (StandaloneCache).
	router.HandleFunc("GET /cdn/get/{cdnid}", errorHandler(handler.GetBlob))

	router.Handle("GET /lib/", http.StripPrefix("/lib/", w2lib.FileServerFS()))
	router.Handle("GET /admin/", http.FileServerFS(web.FS))
	router.Handle("GET /queries/", http.FileServerFS(mustSubFS(data.FS, "sql")))
	router.Handle("GET /favicon.ico", serveFSFile(web.FS, "favicon_io/favicon.ico"))
	router.Handle("GET /site.webmanifest", serveFSFile(web.FS, "favicon_io/site.webmanifest"))
	router.Handle("GET /favicon-16x16.png", serveFSFile(web.FS, "favicon_io/favicon-16x16.png"))
	router.Handle("GET /favicon-32x32.png", serveFSFile(web.FS, "favicon_io/favicon-32x32.png"))
	router.Handle("GET /apple-touch-icon.png", serveFSFile(web.FS, "favicon_io/apple-touch-icon.png"))
	router.Handle("GET /android-chrome-192x192.png", serveFSFile(web.FS, "favicon_io/android-chrome-192x192.png"))
	router.Handle("GET /android-chrome-512x512.png", serveFSFile(web.FS, "favicon_io/android-chrome-512x512.png"))

	v1 := http.NewServeMux()

	v1.HandleFunc("GET /asset/grid", errorHandler(handler.GetAssetGrid))
	v1.HandleFunc("GET /asset/dropdown", errorHandler(handler.GetAssetDropdown))
	v1.HandleFunc("POST /asset/grid", errorHandler(handler.PostAssetGrid))
	v1.HandleFunc("POST /asset/remove", errorHandler(handler.PostAssetRemove))

	v1.HandleFunc("GET /asset/index", errorHandler(handler.GetAssetIndex))
	v1.HandleFunc("POST /asset/import", errorHandler(handler.PostAssetImport))

	v1.HandleFunc("GET /asset/filetype/dropdown", errorHandler(handler.GetAssetFileTypeDropdown))
	v1.HandleFunc("GET /asset/assettype/dropdown", errorHandler(handler.GetAssetTypeDropdown))
	v1.HandleFunc("GET /asset/assetgroup/dropdown", errorHandler(handler.GetAssetGroupDropdown))

	v1.HandleFunc("GET /avatar/grid", errorHandler(handler.GetAvatarGrid))
	v1.HandleFunc("GET /avatar/dropdown", errorHandler(handler.GetAvatarDropdown))
	v1.HandleFunc("POST /avatar/form", errorHandler(handler.PostAvatarForm))
	v1.HandleFunc("POST /avatar/remove", errorHandler(handler.PostAvatarRemove))

	v1.HandleFunc("GET /avatar/slot/dropdown", errorHandler(handler.GetAvatarSlotDropdown))

	v1.HandleFunc("GET /blob/grid", errorHandler(handler.GetBlobGrid))
	v1.HandleFunc("GET /blob/{cdnid}/metadata", errorHandler(handler.GetBlobMetadata))
	v1.HandleFunc("POST /blob/remove", errorHandler(handler.PostBlobRemove))
	v1.HandleFunc("POST /blob/import", errorHandler(handler.PostBlobImport))
	v1.HandleFunc("POST /blob/extract", errorHandler(handler.PostBlobExtract))

	v1.HandleFunc("GET /container/grid", errorHandler(handler.GetContainerGrid))
	v1.HandleFunc("GET /container/dropdown", errorHandler(handler.GetContainerDropdown))
	v1.HandleFunc("POST /container/form", errorHandler(handler.PostContainerForm))
	v1.HandleFunc("POST /container/remove", errorHandler(handler.PostContainerRemove))

	v1.HandleFunc("GET /container/{id}/asset/grid", errorHandler(handler.GetContainerAssetGrid))
	v1.HandleFunc("POST /container/{id}/asset/form", errorHandler(handler.PostContainerAssetForm))
	v1.HandleFunc("POST /container/asset/grid", errorHandler(handler.PostContainerAssetGrid))
	v1.HandleFunc("POST /container/asset/remove", errorHandler(handler.PostContainerAssetRemove))
	v1.HandleFunc("POST /container/asset/reorder", errorHandler(handler.PostContainerAssetReorder))

	v1.HandleFunc("GET /container/{id}/package/grid", errorHandler(handler.GetContainerPackageGrid))
	v1.HandleFunc("POST /container/{id}/package/form", errorHandler(handler.PostContainerPackageForm))
	v1.HandleFunc("POST /container/package/grid", errorHandler(handler.PostContainerPackageGrid))
	v1.HandleFunc("POST /container/package/remove", errorHandler(handler.PostContainerPackageRemove))
	v1.HandleFunc("POST /container/package/reorder", errorHandler(handler.PostContainerPackageReorder))

	v1.HandleFunc("GET /item/grid", errorHandler(handler.GetItemGrid))
	v1.HandleFunc("GET /item/dropdown", errorHandler(handler.GetItemDropdown))
	v1.HandleFunc("POST /item/form", errorHandler(handler.PostItemForm))
	v1.HandleFunc("POST /item/remove", errorHandler(handler.PostItemRemove))

	v1.HandleFunc("GET /item/category/grid", errorHandler(handler.GetItemCategoryGrid))
	v1.HandleFunc("GET /item/category/dropdown", errorHandler(handler.GetItemCategoryDropdown))
	v1.HandleFunc("POST /item/category/form", errorHandler(handler.PostItemCategoryForm))
	v1.HandleFunc("POST /item/category/remove", errorHandler(handler.PostItemCategoryRemove))

	v1.HandleFunc("GET /store/theme/grid", errorHandler(handler.GetStoreThemeGrid))
	v1.HandleFunc("GET /store/theme/dropdown", errorHandler(handler.GetStoreThemeDropdown))
	v1.HandleFunc("POST /store/theme/form", errorHandler(handler.PostStoreThemeForm))
	v1.HandleFunc("POST /store/theme/remove", errorHandler(handler.PostStoreThemeRemove))

	v1.HandleFunc("GET /building/grid", errorHandler(handler.GetBuildingGrid))
	v1.HandleFunc("GET /building/dropdown", errorHandler(handler.GetBuildingDropdown))
	v1.HandleFunc("POST /building/form", errorHandler(handler.PostBuildingForm))
	v1.HandleFunc("POST /building/remove", errorHandler(handler.PostBuildingRemove))

	v1.HandleFunc("GET /npc/grid", errorHandler(handler.GetNPCGrid))
	v1.HandleFunc("GET /npc/dropdown", errorHandler(handler.GetNPCDropdown))
	v1.HandleFunc("POST /npc/form", errorHandler(handler.PostNPCForm))
	v1.HandleFunc("POST /npc/remove", errorHandler(handler.PostNPCRemove))

	v1.HandleFunc("GET /npc/{id}/store/grid", errorHandler(handler.GetNPCStoreItemGrid))
	v1.HandleFunc("POST /npc/{id}/store/form", errorHandler(handler.PostNPCStoreItemForm))
	v1.HandleFunc("POST /npc/store/remove", errorHandler(handler.PostNPCStoreItemRemove))

	v1.HandleFunc("GET /npc/{id}/quest/grid", errorHandler(handler.GetNPCQuestGrid))
	v1.HandleFunc("POST /npc/{id}/quest/form", errorHandler(handler.PostNPCQuestForm))
	v1.HandleFunc("POST /npc/quest/remove", errorHandler(handler.PostNPCQuestRemove))
	v1.HandleFunc("POST /npc/quest/reorder", errorHandler(handler.PostNPCQuestReorder))

	v1.HandleFunc("GET /quest/{id}/step/grid", errorHandler(handler.GetQuestStepGrid))
	v1.HandleFunc("POST /quest/{id}/step/form", errorHandler(handler.PostQuestStepForm))

	v1.HandleFunc("GET /quest/{id}/rule/grid", errorHandler(handler.GetQuestRuleGrid))
	v1.HandleFunc("POST /quest/{id}/rule/form", errorHandler(handler.PostQuestRuleForm))
	v1.HandleFunc("POST /quest/rule/remove", errorHandler(handler.PostQuestRuleRemove))

	v1.HandleFunc("GET /wheel/prize/grid", errorHandler(handler.GetWheelPrizeGrid))
	v1.HandleFunc("POST /wheel/prize/form", errorHandler(handler.PostWheelPrizeForm))
	v1.HandleFunc("POST /wheel/prize/remove", errorHandler(handler.PostWheelPrizeRemove))

	v1.HandleFunc("GET /fish/grid", errorHandler(handler.GetFishGrid))
	v1.HandleFunc("POST /fish/form", errorHandler(handler.PostFishForm))
	v1.HandleFunc("POST /fish/remove", errorHandler(handler.PostFishRemove))

	v1.HandleFunc("GET /oidtype/dropdown", errorHandler(handler.GetOIDTypeDropdown))

	v1.HandleFunc("GET /player/grid", errorHandler(handler.GetPlayerGrid))
	v1.HandleFunc("GET /player/form", errorHandler(handler.GetPlayerForm))
	v1.HandleFunc("POST /player/form", errorHandler(handler.PostPlayerForm))

	v1.HandleFunc("GET /player/{id}/item/grid", errorHandler(handler.GetPlayerItemGrid))
	v1.HandleFunc("POST /player/{id}/item/form", errorHandler(handler.PostPlayerItemForm))
	v1.HandleFunc("POST /player/item/remove", errorHandler(handler.PostPlayerItemRemove))

	v1.HandleFunc("GET /player/{id}/maze/grid", errorHandler(handler.GetPlayerMazeGrid))

	v1.HandleFunc("GET /player/{id}/avatar/grid", errorHandler(handler.GetPlayerAvatarGrid))
	v1.HandleFunc("GET /player/{id}/avatar/dropdown", errorHandler(handler.GetPlayerAvatarDropdown))
	v1.HandleFunc("POST /player/{id}/avatar/form", errorHandler(handler.PostPlayerAvatarForm))
	v1.HandleFunc("POST /player/avatar/remove", errorHandler(handler.PostPlayerAvatarRemove))

	v1.HandleFunc("GET /player/{id}/outfit/grid", errorHandler(handler.GetPlayerOutfitGrid))
	v1.HandleFunc("GET /player/{id}/outfit/dropdown", errorHandler(handler.GetPlayerOutfitDropdown))
	v1.HandleFunc("POST /player/outfit/form", errorHandler(handler.PostPlayerOutfitForm))
	v1.HandleFunc("POST /player/outfit/remove", errorHandler(handler.PostPlayerOutfitRemove))

	v1.HandleFunc("GET /player/{id}/npc/grid", errorHandler(handler.GetPlayerNPCGrid))
	v1.HandleFunc("POST /player/{id}/npc/form", errorHandler(handler.PostPlayerNPCForm))
	v1.HandleFunc("POST /player/npc/remove", errorHandler(handler.PostPlayerNPCRemove))

	v1.HandleFunc("GET /player/{id}/building/grid", errorHandler(handler.GetPlayerBuildingGrid))
	v1.HandleFunc("POST /player/{id}/building/form", errorHandler(handler.PostPlayerBuildingForm))
	v1.HandleFunc("POST /player/building/remove", errorHandler(handler.PostPlayerBuildingRemove))

	v1.HandleFunc("GET /player/{id}/quest/grid", errorHandler(handler.GetPlayerQuestGrid))
	v1.HandleFunc("POST /player/{id}/quest/form", errorHandler(handler.PostPlayerQuestForm))
	v1.HandleFunc("POST /player/quest/remove", errorHandler(handler.PostPlayerQuestRemove))

	v1.HandleFunc("GET /quest/dropdown", errorHandler(handler.GetQuestDropdown))
	v1.HandleFunc("GET /quest/state/dropdown", errorHandler(handler.GetQuestStateDropdown))

	v1.HandleFunc("GET /randname/grid", errorHandler(handler.GetRandnameGrid))
	v1.HandleFunc("POST /randname/form", errorHandler(handler.PostRandnameForm))
	v1.HandleFunc("POST /randname/remove", errorHandler(handler.PostRandnameRemove))

	v1.HandleFunc("GET /siteframe/grid", errorHandler(handler.GetSiteFrameGrid))
	v1.HandleFunc("POST /siteframe/form", errorHandler(handler.PostSiteFrameForm))
	v1.HandleFunc("POST /siteframe/remove", errorHandler(handler.PostSiteFrameRemove))

	v1.HandleFunc("GET /zone/grid", errorHandler(handler.GetZoneGrid))
	v1.HandleFunc("GET /zone/dropdown", errorHandler(handler.GetZoneDropdown))
	v1.HandleFunc("POST /zone/form", errorHandler(handler.PostZoneForm))
	v1.HandleFunc("POST /zone/remove", errorHandler(handler.PostZoneRemove))

	v1.HandleFunc("GET /logs/watch", errorHandler(handler.GetLogsWatch))

	if config.Get().Storage.Explorer {
		v1.HandleFunc("GET /sql", w2explorer.SQLiteSchemaHandler(store.DB()))
		v1.HandleFunc("POST /sql", w2explorer.ExecHandler(store.DB()))
	}

	protected := middleware.Protected(handler.Authenticator())
	router.Handle("/api/v1/", http.StripPrefix("/api/v1", protected(v1)))

	stack := middleware.CreateStack(
		middleware.Secure(),
		middleware.IPExtractor(),
		middleware.Logger(logger),
		middleware.Recover(),
		middleware.RateLimiter(200, 300, 3*time.Minute),
	)

	server := &http.Server{
		Handler:           stack(router),
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return &Server{
		logger: logger,
		server: server,
	}
}

// ListenAndServe returns nil after Shutdown.
func (s *Server) ListenAndServe(address string) error {
	s.server.Addr = address
	s.logger.Info("starting the api server on " + address)
	if err := s.server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) {
	s.logger.Info("shutting down the api server")
	if err := s.server.Shutdown(ctx); err != nil {
		s.logger.Error(err.Error())
	}
}

func serveFSFile(fsys fs.FS, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, fsys, name)
	}
}

func mustSubFS(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func errorHandler(handler HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := handler(w, r)
		if err == nil {
			return
		}

		// client cancelled, do not write anything
		if r.Context().Err() != nil {
			if lw, ok := w.(interface{ SetError(error) }); ok {
				lw.SetError(r.Context().Err())
			}
			return
		}

		if lw, ok := w.(interface{ SetError(error) }); ok {
			lw.SetError(err)
		}

		status := wrap.HTTPStatus(err)
		message := err.Error()

		// do not expose details of 500 errors if not in debug
		if status >= 500 && !strings.HasPrefix(config.Get().Logger.Level, "debug") {
			message = http.StatusText(status)
		}

		res := w2.NewErrorResponse(message)
		res.Write(w, status)
	}
}
