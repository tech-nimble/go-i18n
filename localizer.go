// SPDX-FileCopyrightText: 2025 Nimble Tech
// SPDX-License-Identifier: MIT

package i18n

import (
	base "github.com/nicksnyder/go-i18n/v2/i18n"
)

const defaultLanguage = "ru"

// Localize translates message ids for a single language.
type Localize struct {
	base        *base.Localizer
	defaultBase *base.Localizer
}

// NewLocalize builds a localizer for the given languages.
func NewLocalize(bundle *base.Bundle, langs ...string) *Localize {
	return &Localize{
		base:        base.NewLocalizer(bundle, langs...),
		defaultBase: base.NewLocalizer(bundle, defaultLanguage),
	}
}

// T translates a message id.
func (l *Localize) T(message string) string {
	localizeConfig := base.LocalizeConfig{
		MessageID: message,
	}

	translate, errLoc := l.base.Localize(&localizeConfig)
	if errLoc == nil {
		return translate
	}

	translate, _ = l.defaultBase.Localize(&localizeConfig)
	return translate
}

// Tf translates a message id with template data and a plural count.
func (l *Localize) Tf(message string, templateData map[string]any, pluralCount any) string {
	localizeConfig := base.LocalizeConfig{
		MessageID:    message,
		TemplateData: templateData,
		PluralCount:  pluralCount,
	}

	translate, errLoc := l.base.Localize(&localizeConfig)
	if errLoc == nil {
		return translate
	}

	translate, _ = l.defaultBase.Localize(&localizeConfig)
	return translate
}
