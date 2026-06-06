// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

package i18n

import (
	"github.com/gin-gonic/gin"
)

const (
	httpHeaderLanguageKey       = "X-Language"
	httpHeaderAcceptLanguageKey = "Accept-Language"
)

// Middleware stores the request language in the context.
type Middleware struct {
	settings Settings
}

// NewMiddleware builds the middleware.
func NewMiddleware(settings Settings) *Middleware {
	return &Middleware{settings: settings}
}

// SetLanguage extracts the language from the request and stores it in the context.
func (m *Middleware) SetLanguage(ctx *gin.Context) {
	lang := ctx.GetHeader(httpHeaderLanguageKey)
	if lang == "" {
		lang = ctx.GetHeader(httpHeaderAcceptLanguageKey)
	}

	if !m.settings.IsAvailableLang(lang) {
		lang = m.settings.GetDefaultLang()
	}

	ctx.Request = ctx.Request.WithContext(m.settings.SetLangToContext(ctx.Request.Context(), lang))
}
