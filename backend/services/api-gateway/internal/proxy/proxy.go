package proxy

import (
	"net/http"
	"net/http/httputil"
	"net/url"

	"go.uber.org/zap"
)

func NewReverseProxy(target string, logger *zap.Logger) http.Handler {
	targetURL, err := url.Parse(target)
	if err != nil {
		logger.Fatal("invalid proxy target URL", zap.String("target", target), zap.Error(err))
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)
	proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
		logger.Error("proxy error",
			zap.String("target", target),
			zap.String("path", r.URL.Path),
			zap.Error(err),
		)
		w.WriteHeader(http.StatusBadGateway)
	}

	return proxy
}
