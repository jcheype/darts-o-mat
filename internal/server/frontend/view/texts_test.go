package view

import (
	"slices"
	"testing"
	"time"

	"github.com/sj14/darts-o-mat/internal/common/i18n"
)

// sameInAllLanguages are texts that are the same in every language on purpose; they
// don't count as untranslated.
var sameInAllLanguages = []string{
	"NavBoards", "AroundTheClock", "Cricket", "CricketStandard", "CricketCutThroat", "CricketFifteenToTwenty", "CricketTenToTwenty", "FormMPR", "MPR", "Marks", "SetN", "LegN", "Checkout", "Single", "Triple", "Bull", "Bullseye", "Darts",
	"Board", "ColorName", "Difference", "Finish", "Legs", "Name", "Server", "Sets", "ProjectPage", "AdminTitle", "AdminsTitle", "AccountsTitle", "AdminBadge",
	"PresenceOnline", "PresenceOffline", "DisciplineStandard", "Bot", "Shanghai",
}

// sameInLanguage are texts that are the same as in English in one language only: French
// writes Double, Points, Disciplines, Invitations, Format and Incognito like English, keeps bust and (bot, …), and
// links to the English project page (there is no French one).
var sameInLanguage = map[i18n.Lang][]string{
	i18n.French: {"Double", "Points", "Disciplines", "Invitations", "GameFormat", "Busted", "BotMark", "Incognito", "ProjectPageURL"},
}

// complete are the languages that must have every text translated; for the others the
// test only lists what is missing (and falls back to English).
var complete = []i18n.Lang{i18n.German, i18n.French}

// TestTranslations calls every text in every language and compares it with English: a
// text that comes out the same isn't translated yet.
func TestTranslations(t *testing.T) {
	t.Parallel()
	en := textsOf(i18n.English)
	if empty := i18n.Empty(en); len(empty) > 0 {
		t.Errorf("English texts are empty: %v", empty)
	}
	for _, lang := range i18n.Supported[1:] {
		same := append(slices.Clone(sameInAllLanguages), sameInLanguage[lang]...)
		missing := i18n.Untranslated(en, textsOf(lang), same)
		switch {
		case len(missing) > 0 && slices.Contains(complete, lang):
			t.Errorf("%s: not translated: %v", lang, missing)
		case len(missing) > 0:
			t.Logf("%s: not translated yet (English instead): %v", lang, missing)
		}
	}
}

// French writes numbers with a comma, a no-break space before the percent sign, and the
// singular for 0 and 1.
func TestFrenchFormats(t *testing.T) {
	t.Parallel()
	fr := textsOf(i18n.French)
	if got := fr.Decimal(12.5); got != "12,5" {
		t.Errorf("Decimal = %q, want 12,5", got)
	}
	if got := fr.Percent(0.42); got != "42\u00a0%" {
		t.Errorf("Percent = %q, want 42 %%", got)
	}
	for n, want := range map[int]string{0: "0 manche gagnée", 1: "1 manche gagnée", 2: "2 manches gagnées"} {
		if got := fr.LegsWon(n); got != want {
			t.Errorf("LegsWon(%d) = %q, want %q", n, got, want)
		}
	}
	if got := fr.Date(time.Date(2026, time.October, 30, 12, 0, 0, 0, time.Local)); got != "30/10/2026" {
		t.Errorf("Date = %q, want 30/10/2026", got)
	}
	if name, flag := languageName(i18n.French), languageFlag(i18n.French); name != "Français" || flag != "🇫🇷" {
		t.Errorf("language choice shows %q %q", name, flag)
	}
}
