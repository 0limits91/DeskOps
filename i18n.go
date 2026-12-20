package main

import (
	"fmt"
	"sync/atomic"
)

// Lingua: i testi sono scritti in italiano; in inglese passano dal catalogo en (i18n_en.go).
// Le frasi fisse si traducono dove vengono mostrate (fumetti, interfaccia, barra); quelle composte usano Tf.

var english atomic.Bool

// T traduce una frase se la lingua è l'inglese e la frase è nel catalogo.
func T(s string) string {
	if english.Load() {
		if e, ok := en[s]; ok {
			return e
		}
	}
	return s
}

// Tf: come fmt.Sprintf, con il modello tradotto.
func Tf(format string, a ...any) string { return fmt.Sprintf(T(format), a...) }

var langNames = []string{"Italiano", "English"}
