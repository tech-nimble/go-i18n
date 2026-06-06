// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

// Package i18n provides language detection, localization and a Gin middleware
// for selecting the request language.
package i18n

import (
	"context"

	"github.com/nicksnyder/go-i18n/v2/i18n"
)

// Settings exposes the language configuration the middleware relies on.
type Settings interface {
	GetDefaultLang() string
	IsAvailableLang(lang string) bool
	SetLangToContext(ctx context.Context, lang string) context.Context
}

const (
	defaultLang = "ru"
	kkLang      = "kk"
	enLang      = "en"
)

type langKey struct{}

var defaultAvailableLanguages = []string{defaultLang, kkLang, enLang}

// Lang resolves the active language from a context.
type Lang struct {
	defaultLang        string
	availableLanguages []string
	localizes          map[string]*Localize
}

// NewLang builds a Lang from the given default and available languages.
func NewLang(defaultLang string, availableLanguages []string, bundle *i18n.Bundle) *Lang {
	localizes := map[string]*Localize{}

	for _, l := range availableLanguages {
		localizes[l] = NewLocalize(bundle, l)
	}

	return &Lang{
		defaultLang:        defaultLang,
		availableLanguages: availableLanguages,
		localizes:          localizes,
	}
}

// NewDefault builds a Lang with the default set of languages.
func NewDefault(bundle *i18n.Bundle) *Lang {
	return NewLang(defaultLang, defaultAvailableLanguages, bundle)
}

// GetLocalize returns the localizer for the context language.
func (s *Lang) GetLocalize(ctx context.Context) *Localize {
	lang := s.GetLangFromContext(ctx)

	if l, ok := s.localizes[lang]; ok {
		return l
	}

	return nil
}

// GetDefaultLang returns the default language.
func (s *Lang) GetDefaultLang() string {
	return s.defaultLang
}

// GetLangFromContext returns the language stored in the context, or the default.
func (s *Lang) GetLangFromContext(ctx context.Context) string {
	if lang, ok := ctx.Value(langKey{}).(string); ok {
		if s.IsAvailableLang(lang) {
			return lang
		}
	}

	return s.GetDefaultLang()
}

// SetLangToContext stores the language in the context if it is supported.
func (s *Lang) SetLangToContext(ctx context.Context, lang string) context.Context {
	if ok := s.IsAvailableLang(lang); !ok {
		return ctx
	}

	return context.WithValue(ctx, langKey{}, lang)
}

// IsAvailableLang reports whether the language is supported.
// An empty string is treated as unsupported.
func (s *Lang) IsAvailableLang(lang string) bool {
	if lang == "" {
		return false
	}

	for _, l := range s.availableLanguages {
		if l == lang {
			return true
		}
	}

	return false
}
