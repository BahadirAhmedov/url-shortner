package redirect

import (
	"errors"
	"net/http"

	"log/slog"

	resp "example.com/m/internal/lib/api/responce"
	"example.com/m/internal/lib/logger/sl"
	"example.com/m/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

// URLGetter is an interface for getting url by alias.
//
//go:generate go run github.com/vektra/mockery/v2@v2.28.2 --name=URLGetter
type URLGetter interface {
	GetURL(alias string) (string, error)
}

func New(log *slog.Logger, urlGetter URLGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.url.redirect.New"
	
		log := log.With(
			slog.String("op", op),
			slog.String("request_id", middleware.GetReqID(r.Context())),
		)

		alias := chi.URLParam(r, "alias")
		if alias == "" {
			log.Info("alias is empty")

			render.JSON(w, r, resp.Error("invalid request"))

			return
		}

		resURL, err := urlGetter.GetURL(alias)
		if errors.Is(err, storage.ErrURLNotFound) {
			log.Info("url not found", "alias", alias)

			render.JSON(w, r, resp.Error("not found"))

			return
		}
		if err != nil {
			log.Error("failed to get url", sl.Err(err))

			render.JSON(w, r, resp.Error("internal error"))

			return
		}

		log.Info("got url", slog.String("url", resURL))

		// redirect to found url
	
		// Кто-то миожет сказать что нужно указать http.StatusMovedPermanently = 301 либо http.StatusFound = 302 - 
		// разница в точм что 301 говорит о том что ресурс перемещен на всегда, клиенты эта могут кешировать, если -
		// у нас по alias у нас поменяется url или мы вообще удалим этот url из своей базы данных то соответственно -
		// страничка по этой ссылке поменяется, а браузер в случае кода 301 закеширует, если мы удалим url он все еще будет -
		// редайректить его на сатрую страницу, этого быть не должно, мы говорим StatusFound и такое браузер по идее кэшировать не -
		// должен    
		http.Redirect(w, r, resURL, http.StatusFound)
	}
}