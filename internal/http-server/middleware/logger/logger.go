package mwLogger

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"log/slog"
)

func New(log *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		// Создаем копию логера добавляя как подсказку что это component middleware/logger - 
		// тоесть это параметр который будет выводится с каждой строчкой логов
		log := log.With(
			slog.String("component", "middleware/logger"),
		)

		// Выводим строчку что middleware enabled чтобы знать что такой хендлер у нас есть - 
		// эта строчка будет выведена при запуске приложения, тоесть один раз, а не при каждом -
		// входящем запросе
		log.Info("logger middleware enabled")

		fn := func(w http.ResponseWriter, r *http.Request) {
			// Содержимое внутренней части хендлера - это часть которая будет выполняться при каждом - 
			// запросе, тоесть она будет находиться в цепочке хендлеров 
			// Это часть будет выполняться до обработки запроса 
			entry := log.With(
				// Информация о запросе
				slog.String("method", r.Method), 
				slog.String("path", r.URL.Path),
				slog.String("remote_addr", r.RemoteAddr),
				slog.String("user_agent", r.UserAgent()),
				// GetReqID() к каждому запросу какой-то requestId присваивается в логе по этому запросу мы -
				// добавляем id чтобы потом его можно было достать 
				slog.String("request_id", middleware.GetReqID(r.Context())),
			)

			// NewWrapResponseWriter - он нужен для того чтобы получить сведения об ответе 
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			
			
			t1 := time.Now()
			defer func() {
				entry.Info("request completed",
					slog.Int("status", ww.Status()),
					slog.Int("bytes", ww.BytesWritten()),
					slog.String("duration", time.Since(t1).String()),
				)
			}()

			// Мы передаем управление следующему хендлеру в цепочке, тоесть у нас возможно какой-то middleware после этого -
			// будет вызван, и после этого в какой-то момент будет вызван хендлер который обрабатывает непосредственно сам запрос - 
			//  а потом будет выполнена функция defer func() { entry.Info("request completed", ...} defer будет выполнен после окончатнльного - 
			// обработки запроса 

			next.ServeHTTP(ww, r)
		}

		return http.HandlerFunc(fn)
	}
}