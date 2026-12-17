package main

import (
	"bytes"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

// sounds: effetti generati al volo, niente file audio.
type sounds struct {
	ctx                  *audio.Context
	click, granted, thud []byte
	stepFloor, stepWin   []byte
	jet                  *audio.Player
}

// pcm genera n campioni stereo a 16 bit da f(t) in [-1, 1].
func pcm(n int, f func(t float64) float64) []byte {
	b := make([]byte, n*4)
	for i := 0; i < n; i++ {
		v := int16(clamp(f(float64(i)/sampleRate), -1, 1) * 32767)
		b[4*i], b[4*i+1], b[4*i+2], b[4*i+3] = byte(v), byte(v>>8), byte(v), byte(v>>8)
	}
	return b
}

func newSounds() *sounds {
	r := rand.New(rand.NewSource(7))
	s := &sounds{ctx: audio.NewContext(sampleRate)}
	// tasto: colpo di rumore che si spegne in fretta
	s.click = pcm(sampleRate/40, func(t float64) float64 {
		return (r.Float64()*2-1)*math.Exp(-t*260)*0.5 + math.Sin(2*math.Pi*1800*t)*math.Exp(-t*400)*0.3
	})
	// "accesso ottenuto": due note a onda quadra
	s.granted = pcm(sampleRate*45/100, func(t float64) float64 {
		f := 880.0
		if t > 0.15 {
			f = 1320
		}
		return math.Copysign(0.16, math.Sin(2*math.Pi*f*t)) * math.Min(1, (0.45-t)*20)
	})
	// atterraggio: tonfo grave
	s.thud = pcm(sampleRate/8, func(t float64) float64 {
		return math.Sin(2*math.Pi*(90-200*t)*t) * math.Exp(-t*30) * 0.6
	})
	// jetpack: rumore filtrato che tremola, in loop
	lp := 0.0
	jet := pcm(sampleRate, func(t float64) float64 {
		lp += (r.Float64()*2 - 1 - lp) * 0.08
		return lp * (0.9 + 0.1*math.Sin(2*math.Pi*9*t)) * 1.6
	})
	s.jet, _ = s.ctx.NewPlayer(audio.NewInfiniteLoop(bytes.NewReader(jet), int64(len(jet))))
	s.jet.SetVolume(0.35)
	return s
}

func (s *sounds) play(b []byte, vol float64) {
	p := s.ctx.NewPlayerFromBytes(b)
	p.SetVolume(vol)
	p.Play()
}

func (s *sounds) jetOn(on bool) {
	switch {
	case on && !s.jet.IsPlaying():
		s.jet.Play()
	case !on && s.jet.IsPlaying():
		s.jet.Pause()
	}
}

// voice: "bla bla" stilizzato, una sillaba ogni qualche lettera; più acuto se è di buon umore.
func (s *sounds) voice(text string, pitch float64) {
	n := len([]rune(text)) / 5
	if n < 2 {
		n = 2
	}
	if n > 9 {
		n = 9
	}
	r := rand.New(rand.NewSource(int64(len(text))))
	syl := sampleRate * 7 / 100
	gap := sampleRate * 3 / 100
	freqs := make([]float64, n)
	for i := range freqs {
		freqs[i] = pitch * (0.85 + 0.35*r.Float64())
	}
	b := pcm(n*(syl+gap), func(t float64) float64 {
		i := int(t * sampleRate / float64(syl+gap))
		u := t*sampleRate - float64(i*(syl+gap))
		if i >= n || u > float64(syl) {
			return 0
		}
		env := math.Sin(math.Pi * u / float64(syl))
		f := freqs[i]
		return (math.Sin(2*math.Pi*f*t) + 0.4*math.Sin(4*math.Pi*f*t)) * env * 0.22
	})
	s.play(b, 0.35)
}

// step: passo; sulla barra delle applicazioni più cupo, sulle finestre più secco.
func (s *sounds) step(onWindow bool) {
	if s.stepFloor == nil {
		s.stepFloor = pcm(sampleRate/25, func(t float64) float64 { return math.Sin(2*math.Pi*140*t) * math.Exp(-t*90) * 0.5 })
		s.stepWin = pcm(sampleRate/30, func(t float64) float64 { return math.Sin(2*math.Pi*620*t) * math.Exp(-t*160) * 0.35 })
	}
	if onWindow {
		s.play(s.stepWin, 0.18)
	} else {
		s.play(s.stepFloor, 0.25)
	}
}
