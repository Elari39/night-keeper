package main

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/audio"
)

const sfxRate = 32000

type sounds struct {
	slash1, slash2, slash3               *audio.Sound
	hit, heavyHit, cut, kill, dash, hurt *audio.Sound
	burst, ready, clear, choose, phase   *audio.Sound
	victory, defeat                      *audio.Sound
	qte, slow, bow, crossbow             *audio.Sound
	cast, chakram, uiTick                *audio.Sound
	warnCharge, warnBlast                *audio.Sound
	music                                *musicEngine
	rng                                  *rand.Rand
	lastUITick                           time.Time
	volumeScale                          float64
	volumeScaleSet                       bool

	// Cross-frame active SFX voice list (bounded fixed array, zero heap alloc
	// per frame): managed in sfx_voices.go.
	active  [maxActiveVoices]activeVoice
	activeN int
	warnCD  int
	warnPan float64
}

// synthSound renders a mono one-shot, normalizes its peak and trims both
// edges so even the busiest layered effect can never clip the mixer.
func synthSound(d float64, f func(t float64) float64) *audio.Sound {
	n := int(d * sfxRate)
	buf := make([]float32, n)
	for i := range buf {
		t := float64(i) / sfxRate
		edge := min(t/0.0015, (d-t)/0.015, 1)
		buf[i] = float32(f(t) * edge)
	}
	normalizePCM(buf, 0.92)
	return audio.NewSound(sfxRate, 1, buf)
}

// midiHzTable precomputes MIDI 0..127 frequencies once (exact math.Pow values)
// so neither SFX sample loops nor BGM note loops recompute Pow per sample/note.
var midiHzTable = func() [128]float64 {
	var t [128]float64
	for m := range t {
		t[m] = 440 * math.Pow(2, float64(m-69)/12)
	}
	return t
}()

func midiHz(m int) float64 {
	if m >= 0 && m < 128 {
		return midiHzTable[m]
	}
	return 440 * math.Pow(2, float64(m-69)/12)
}

func noiseGen(seed uint64) func() float64 {
	rng := rand.New(rand.NewPCG(seed, seed^0xa0761d6478bd642f))
	return func() float64 { return rng.Float64()*2 - 1 }
}

func softKey(f, t float64) float64 {
	if t <= 0 {
		return 0
	}
	return (math.Sin(2*math.Pi*f*t) + 0.25*math.Sin(4*math.Pi*f*t)*math.Exp(-t*3) +
		0.2*math.Sin(2*math.Pi*f*14*t)*math.Exp(-t*25)) * min(t/0.004, 1)
}

func softPluck(f, t float64) float64 {
	if t <= 0 {
		return 0
	}
	return (math.Sin(2*math.Pi*f*t) + 0.5*math.Sin(4*math.Pi*f*t)*math.Exp(-t*6) +
		0.25*math.Sin(6*math.Pi*f*t)*math.Exp(-t*10)) * math.Exp(-t*2.2) * min(t/0.003, 1)
}

func bellKey(f, t float64) float64 {
	if t <= 0 {
		return 0
	}
	return (math.Sin(2*math.Pi*f*t) +
		0.42*math.Sin(2*math.Pi*f*2.76*t+0.4)*math.Exp(-t*9) +
		0.2*math.Sin(2*math.Pi*f*5.4*t)*math.Exp(-t*16)) * math.Exp(-t*3.2) * min(t/0.003, 1)
}

// melody precomputes note frequencies and onset times ONCE (never inside the
// per-sample closure), so synthesizing a melody never allocates slices/closures
// or computes midiHz per audio sample.
func melody(notes []int, step, decay, gain float64) func(t float64) float64 {
	freqs := make([]float64, len(notes))
	starts := make([]float64, len(notes))
	for i, m := range notes {
		freqs[i] = midiHz(m)
		starts[i] = float64(i) * step
	}
	return func(t float64) float64 {
		var s float64
		for i := range freqs {
			nt := t - starts[i]
			if nt > 0 {
				s += softPluck(freqs[i], nt) * math.Exp(-nt*decay)
			}
		}
		return s * gain
	}
}

func newSounds() *sounds {
	rng := rand.New(rand.NewPCG(19, 37))
	s := &sounds{rng: rng}
	s.music = newMusicEngine()

	// Slash 1: a light silk-cut swish.
	n1 := noiseGen(111)
	var lp1 float64
	s.slash1 = synthSound(0.18, func(t float64) float64 {
		n := n1()
		lp1 += (n - lp1) * 0.22
		air := n - lp1
		bump := math.Exp(-math.Pow((t-0.052)/0.043, 2))
		tone := math.Sin(2 * math.Pi * (720 - 2500*t) * t)
		return air*0.62*bump*min(t/0.012, 1) + tone*0.34*math.Exp(-t*27)
	})
	// Slash 2: brighter, slightly longer returning cut.
	n2 := noiseGen(222)
	var lp2 float64
	s.slash2 = synthSound(0.21, func(t float64) float64 {
		n := n2()
		lp2 += (n - lp2) * 0.32
		air := n - lp2
		bump := math.Exp(-math.Pow((t-0.063)/0.052, 2))
		tone := math.Sin(2*math.Pi*(880-3100*t)*t) + 0.3*math.Sin(2*math.Pi*(1760-5200*t)*t)
		return air*0.66*bump*min(t/0.012, 1) + tone*0.34*math.Exp(-t*24)
	})
	// Slash 3: wide, heavy crescent finisher with a low thrum under the steel.
	n3 := noiseGen(333)
	var lp3, lp3b float64
	s.slash3 = synthSound(0.30, func(t float64) float64 {
		n := n3()
		lp3 += (n - lp3) * 0.18
		lp3b += (n - lp3b) * 0.55
		air := (n - lp3) + (n-lp3b)*0.35
		bump := math.Exp(-math.Pow((t-0.09)/0.072, 2))
		tone := math.Sin(2*math.Pi*(980-3300*t)*t) * math.Exp(-t*18)
		thrum := math.Sin(2*math.Pi*(165-260*t)*t) * math.Exp(-t*17)
		return air*0.7*bump*min(t/0.018, 1) + tone*0.32 + thrum*0.42*min(t/0.03, 1)
	})
	// Regular hit: tight chest thump plus a crisp lacquer crack.
	nh := noiseGen(444)
	var hPrev float64
	s.hit = synthSound(0.17, func(t float64) float64 {
		n := nh()
		hp := n - 0.62*hPrev
		hPrev = n
		thump := math.Sin(2*math.Pi*(168-330*t)*t) * math.Exp(-t*32)
		crack := hp * math.Exp(-t*78)
		ring := math.Sin(2*math.Pi*470*t) * math.Exp(-t*65)
		return thump*0.86 + crack*0.46 + ring*0.24
	})
	// Heavy hit: deep sub drop, broad crunch and a short metallic clang.
	nhv := noiseGen(555)
	var hvPrev float64
	s.heavyHit = synthSound(0.38, func(t float64) float64 {
		n := nhv()
		hp := n - 0.55*hvPrev
		hvPrev = n
		sub := math.Sin(2*math.Pi*(92-140*t)*t) * math.Exp(-t*17)
		crunch := hp * math.Exp(-t*52)
		clang := (math.Sin(2*math.Pi*735*t) + 0.55*math.Sin(2*math.Pi*1105*t+0.4)) * math.Exp(-t*24)
		late := math.Max(0, t-0.045)
		boom := 0.0
		if late > 0 {
			boom = math.Sin(2*math.Pi*(64+60*math.Exp(-late*20))*late) * math.Exp(-late*13)
		}
		return sub*0.78 + crunch*0.56 + clang*0.24 + boom*0.32
	})
	// Slash cutting an enemy projectile: a glassy, quick shatter.
	nc := noiseGen(666)
	s.cut = synthSound(0.17, func(t float64) float64 {
		n := nc()
		glass := math.Sin(2*math.Pi*2380*t)*math.Exp(-t*38) + 0.58*math.Sin(2*math.Pi*3350*t+0.6)*math.Exp(-t*46)
		return glass*0.5 + n*math.Exp(-t*115)*0.5
	})
	// Kill: a tiny downward whiff and a bright ascending blessing.
	nk := noiseGen(777)
	var kLp float64
	s.kill = synthSound(0.38, func(t float64) float64 {
		n := nk()
		kLp += (n - kLp) * 0.2
		whiff := (n - kLp) * math.Exp(-t*26) * min(t/0.01, 1)
		bless := bellKey(midiHz(81), t-0.015)*0.42 + bellKey(midiHz(88), t-0.085)*0.3
		thud := math.Sin(2*math.Pi*82*t) * math.Exp(-t*28) * 0.35
		return whiff*0.42 + bless + thud
	})
	// Dash: rising wind and a faint cyan chime at the tail.
	nd := noiseGen(888)
	var dLp, dLp2 float64
	s.dash = synthSound(0.25, func(t float64) float64 {
		n := nd()
		dLp += (n - dLp) * 0.1
		dLp2 += (n - dLp2) * 0.45
		air := n - dLp*0.7 - dLp2*0.3
		env := math.Exp(-math.Pow((t-0.065)/0.07, 2)) * min(t/0.02, 1)
		chime := bellKey(midiHz(88), t-0.055) * 0.22
		return air*0.62*env + chime
	})
	// Hurt: a raw scrape and a short dissonant lance.
	nu := noiseGen(999)
	var uPrev float64
	s.hurt = synthSound(0.44, func(t float64) float64 {
		n := nu()
		hp := n - 0.5*uPrev
		uPrev = n
		drop := math.Sin(2*math.Pi*(182-130*t)*t) * math.Exp(-t*10)
		scrape := hp * math.Exp(-t*35)
		sting := math.Sin(2*math.Pi*933*t+0.7) * math.Exp(-t*20) * 0.22
		return drop*0.8 + scrape*0.4 + sting
	})
	// Lantern burst: sub drop, long tail, rising bells and a warm chord.
	nb := noiseGen(1010)
	burstSpells := melody([]int{62, 69, 74, 81, 86}, 0.07, 3.4, 0.30)
	s.burst = synthSound(1.25, func(t float64) float64 {
		n := nb()
		boom := math.Sin(2*math.Pi*(54+90*math.Exp(-t*16))*t) * math.Exp(-t*4.2)
		rumble := math.Sin(2*math.Pi*44*t) * math.Exp(-t*2.6) * 0.25
		crack := n * math.Exp(-t*15) * 0.34
		pad := softKey(midiHz(50), t)*0.13 + softKey(midiHz(57), t)*0.12 + softKey(midiHz(62), t)*0.11 +
			softKey(midiHz(66), t)*0.09 + softKey(midiHz(69), t)*0.09
		spells := burstSpells(t)
		bells := bellKey(midiHz(74), t-0.02)*0.22 + bellKey(midiHz(81), t-0.15)*0.2 + bellKey(midiHz(86), t-0.28)*0.16
		return boom*0.72 + rumble + crack + pad*min(t*5, 1) + spells + bells
	})
	// Energy full: a clear two-note "lantern is ready" chime.
	nr := noiseGen(1212)
	s.ready = synthSound(0.62, func(t float64) float64 {
		n := nr()
		chime := bellKey(midiHz(81), t)*0.42 + bellKey(midiHz(86), t-0.105)*0.4 + bellKey(midiHz(93), t-0.20)*0.18
		air := n * math.Exp(-t*95) * 0.22
		return chime + air
	})
	// Stage clear: rising plucked phrase with a soft bell halo.
	ncl := noiseGen(1313)
	clearArp := melody([]int{74, 78, 81, 86, 90}, 0.085, 2.8, 0.28)
	s.clear = synthSound(1.35, func(t float64) float64 {
		n := ncl()
		arp := clearArp(t)
		halo := bellKey(midiHz(74), t)*0.14 + bellKey(midiHz(81), t-0.12)*0.12 + softKey(midiHz(50), t)*0.12 + softKey(midiHz(57), t)*0.11
		return arp + halo + n*math.Exp(-t*70)*0.12
	})
	// Upgrade chosen: a soft, bright bell dyad.
	s.choose = synthSound(0.52, func(t float64) float64 {
		return bellKey(midiHz(81), t)*0.36 + bellKey(midiHz(88), t-0.085)*0.32 + softKey(midiHz(57), t)*0.16
	})
	// Boss phase: a growling roar and a gong-like metallic shiver.
	nph := noiseGen(1414)
	s.phase = synthSound(1.15, func(t float64) float64 {
		n := nph()
		growl := math.Sin(2*math.Pi*(72-28*t+9*math.Sin(2*math.Pi*3*t))*t) * 0.58
		gong := (math.Sin(2*math.Pi*118*t) + 0.5*math.Sin(2*math.Pi*187*t+0.8) + 0.3*math.Sin(2*math.Pi*311*t)) * math.Exp(-t*3.8) * 0.35
		return growl*min(t*12, 1)*math.Exp(-t*2.7) + gong + n*math.Exp(-t*7)*0.22
	})
	// Victory: ascending heroic cadence with warm support.
	victoryPhrase := melody([]int{74, 78, 81, 83, 81, 86, 90}, 0.135, 1.8, 0.25)
	s.victory = synthSound(2.3, func(t float64) float64 {
		m := victoryPhrase(t)
		pad := softKey(midiHz(50), t)*0.12 + softKey(midiHz(57), t)*0.11 + softKey(midiHz(62), t)*0.1 + softKey(midiHz(66), t)*0.07
		bells := bellKey(midiHz(81), t-0.75)*0.2 + bellKey(midiHz(86), t-0.90)*0.16
		hit := math.Sin(2*math.Pi*72*t) * math.Exp(-t*10) * 0.22
		return m*0.82 + pad*min(t*2.5, 1) + bells + hit
	})
	// Defeat: falling four-note sigh over a low drone (note hz hoisted outside closure).
	defeatHz := [4]float64{midiHz(69), midiHz(65), midiHz(64), midiHz(57)}
	s.defeat = synthSound(1.85, func(t float64) float64 {
		var x float64
		for i := range defeatHz {
			nt := t - float64(i)*0.27
			if nt > 0 {
				x += softKey(defeatHz[i], nt) * math.Exp(-nt*2.2) * 0.33
			}
		}
		drone := math.Sin(2*math.Pi*55*t)*0.16*math.Exp(-t*1.8) + softKey(midiHz(38), t)*0.12
		return x + drone
	})
	// Perfect dodge (QTE): crisp crystalline bell triad with a rising spark.
	s.qte = synthSound(0.62, func(t float64) float64 {
		bells := bellKey(midiHz(86), t)*0.44 + bellKey(midiHz(93), t-0.06)*0.36 + bellKey(midiHz(98), t-0.12)*0.28
		spark := softPluck(midiHz(74), t) * math.Exp(-t*9) * 0.24
		return bells + spark
	})
	// Slow field shimmer (played standalone only when no QTE chime fires).
	nsl := noiseGen(1515)
	var slp float64
	s.slow = synthSound(0.52, func(t float64) float64 {
		n := nsl()
		slp += (n - slp) * (0.22 - 0.12*min(t, 0.5))
		air := (n - slp) * math.Exp(-t*8) * 0.22
		pad := softKey(midiHz(74), t)*0.12 + softKey(midiHz(69), t)*0.10
		return air + pad*math.Exp(-t*3.2)
	})
	// Bow release: taut string twang plus a short arrow whoosh.
	nbw := noiseGen(1616)
	var bwlp float64
	s.bow = synthSound(0.17, func(t float64) float64 {
		n := nbw()
		bwlp += (n - bwlp) * 0.3
		air := (n - bwlp) * math.Exp(-t*32) * 0.34
		twang := math.Sin(2*math.Pi*(540-1900*t)*t) * math.Exp(-t*25)
		body := math.Sin(2*math.Pi*1080*t) * math.Exp(-t*55) * 0.22
		return twang*0.62 + body + air
	})
	// Crossbow bolt: heavier mechanical string snap and punchy low twang.
	ncb := noiseGen(1717)
	s.crossbow = synthSound(0.21, func(t float64) float64 {
		n := ncb()
		snap := n * math.Exp(-t*160) * 0.50
		twang := math.Sin(2*math.Pi*(260-820*t)*t) * math.Exp(-t*19)
		kick := math.Sin(2*math.Pi*(120-280*t)*t) * math.Exp(-t*34) * 0.45
		return twang*0.70 + kick + snap
	})
	// Caster star spark: bright plucked bell with a soft shimmer tail.
	s.cast = synthSound(0.25, func(t float64) float64 {
		return softPluck(midiHz(78), t)*math.Exp(-t*8)*0.55 + bellKey(midiHz(90), t)*0.22 + softKey(midiHz(66), t)*0.12
	})
	// Chakram throw: spinning metallic hum with a rotational wobble.
	nch := noiseGen(1818)
	var chlp float64
	s.chakram = synthSound(0.27, func(t float64) float64 {
		n := nch()
		chlp += (n - chlp) * 0.4
		mod := 0.55 + 0.45*math.Sin(2*math.Pi*44*t)
		hum := (math.Sin(2*math.Pi*640*t) + 0.35*math.Sin(2*math.Pi*962*t)) * mod * math.Exp(-t*12)
		air := (n - chlp) * math.Exp(-t*14) * 0.28
		return hum*0.34 + air
	})
	// UI hover / menu tick: a tiny warm lacquer wood tap.
	s.uiTick = synthSound(0.075, func(t float64) float64 {
		return softPluck(midiHz(84), t)*math.Exp(-t*46)*0.65 + math.Sin(2*math.Pi*1480*t)*math.Exp(-t*100)*0.2
	})
	// Enemy heavy windup cue: short rising tension tone (non-shrill, panned later).
	nwc := noiseGen(2024)
	var wclp float64
	s.warnCharge = synthSound(0.16, func(t float64) float64 {
		n := nwc()
		wclp += (n - wclp) * 0.16
		f := 310 + 1900*t
		tone := math.Sin(2*math.Pi*f*t) * 0.55
		air := (n - wclp) * 0.30
		return (tone + air) * min(t/0.025, 1) * math.Exp(-t*8)
	})
	// Hazard rune detonation: low thump with brief warm debris burst.
	nwb := noiseGen(2125)
	s.warnBlast = synthSound(0.22, func(t float64) float64 {
		n := nwb()
		boom := math.Sin(2*math.Pi*(150-360*t)*t) * math.Exp(-t*16) * 0.9
		crack := n * math.Exp(-t*42) * 0.35
		return boom + crack
	})
	return s
}

func (s *sounds) setVolumeScale(v float64) {
	s.volumeScale = min(1, max(0, v))
	s.volumeScaleSet = true
}

func (s *sounds) effectiveVolumeScale() float64 {
	if s == nil || !s.volumeScaleSet {
		return 1
	}
	return s.volumeScale
}

// uiClick plays a quiet menu tick, throttled and safe on nil or muted receivers.
func (s *sounds) uiClick(muted bool) {
	if s == nil || muted || s.uiTick == nil {
		return
	}
	now := time.Now()
	if now.Sub(s.lastUITick) < 28*time.Millisecond {
		return
	}
	s.lastUITick = now
	s.uiTick.NewPlayer().SetVolume(0.30 * s.effectiveVolumeScale()).SetSpeed(0.96 + s.rng.Float64()*0.08).Play()
}

// uiConfirm plays a soft affirmative bell on primary menu confirmations.
func (s *sounds) uiConfirm(muted bool) {
	if s == nil || muted || s.choose == nil {
		return
	}
	s.choose.NewPlayer().SetVolume(0.36 * s.effectiveVolumeScale()).SetSpeed(1.0).Play()
}

func (s *sounds) setEventPan(pan float64) {
	if s == nil {
		return
	}
	s.warnPan = min(0.85, max(-0.85, pan))
}

// play plays the given events with single-batch limits PLUS cross-frame voice
// caps, total voice limit with priority preemption, stereo pan on positional
// enemy warning cues, and instant silence of active voices when muted.
func (s *sounds) play(evs []soundEvent, muted bool) {
	if s == nil {
		return
	}
	if muted {
		s.stopAllVoices()
		return
	}
	if s.warnCD > 0 {
		s.warnCD--
	}
	s.pruneVoices()
	volScale := s.effectiveVolumeScale()
	if volScale <= 0 || len(evs) == 0 {
		return
	}
	rndF := func() float64 {
		if s.rng != nil {
			return s.rng.Float64()
		}
		return 0.5
	}
	var played [evMenu + 1]int
	hasQte := false
	for _, ev := range evs {
		if ev == evQte {
			hasQte = true
			break
		}
	}
	for _, ev := range evs {
		if int(ev) < 0 || int(ev) > int(evMenu) {
			continue
		}
		// QTE chime already carries the slow-field onset in the same frame.
		if ev == evSlow && hasQte {
			continue
		}
		if ev == evWarnCharge && s.warnCD > 0 {
			continue
		}
		limit := 1
		switch ev {
		case evHit:
			limit = 4
		case evCrit:
			limit = 3
		case evHeavyHit, evCut, evKill, evChakram:
			limit = 2
		case evBow, evCrossbow, evCast:
			limit = 3
		case evWarnBlast:
			limit = 3
		}
		if played[ev] >= limit {
			continue
		}
		// Cross-frame per-type voice cap (checked BEFORE creating a player).
		if s.countActiveEvent(ev) >= voiceEventCap(ev) {
			continue
		}
		prio := voicePriority(ev)
		if !s.evictLowestFor(prio) {
			continue
		}
		played[ev]++

		var snd *audio.Sound
		volume, speed := 1.0, 0.95+rndF()*0.10
		switch ev {
		case evSlash1:
			snd, volume, speed = s.slash1, 0.62, 0.94+rndF()*0.10
		case evSlash2:
			snd, volume, speed = s.slash2, 0.68, 0.96+rndF()*0.08
		case evSlash3:
			snd, volume, speed = s.slash3, 0.82, 0.95+rndF()*0.06
		case evHit:
			snd, volume, speed = s.hit, 0.62, 0.92+rndF()*0.16
		case evCrit:
			// Reuse the metallic cut PCM pitched down for a heavier critical bite.
			// Uses only the audio layer's own rndF (never world RNG streams).
			snd, volume, speed = s.cut, 0.72, 0.78+rndF()*0.06
		case evHeavyHit:
			snd, volume, speed = s.heavyHit, 0.82, 0.94+rndF()*0.10
		case evCut:
			snd, volume, speed = s.cut, 0.58, 0.9+rndF()*0.22
		case evKill:
			snd, volume, speed = s.kill, 0.68, 0.94+rndF()*0.12
		case evDash:
			snd, volume = s.dash, 0.58
		case evHurt:
			snd, volume, speed = s.hurt, 0.82, 1
		case evBurst:
			snd, volume, speed = s.burst, 0.88, 1
		case evReady:
			snd, volume, speed = s.ready, 0.68, 1
		case evStageClear:
			snd, volume, speed = s.clear, 0.80, 1
		case evChoose:
			snd, volume, speed = s.choose, 0.72, 1
		case evBossPhase:
			snd, volume, speed = s.phase, 0.76, 1
		case evVictory:
			snd, volume, speed = s.victory, 0.88, 1
		case evDefeat:
			snd, volume, speed = s.defeat, 0.82, 1
		case evQte:
			snd, volume, speed = s.qte, 0.80, 1
		case evSlow:
			snd, volume, speed = s.slow, 0.42, 0.96+rndF()*0.08
		case evBow:
			snd, volume, speed = s.bow, 0.48, 0.94+rndF()*0.12
		case evCrossbow:
			snd, volume, speed = s.crossbow, 0.60, 0.94+rndF()*0.12
		case evCast:
			snd, volume, speed = s.cast, 0.46, 0.95+rndF()*0.10
		case evChakram:
			snd, volume, speed = s.chakram, 0.44, 0.95+rndF()*0.10
		case evWarnCharge:
			snd, volume, speed = s.warnCharge, 0.55, 1.0
		case evWarnBlast:
			snd, volume, speed = s.warnBlast, 0.58, 0.96+rndF()*0.08
		case evMenu:
			snd, volume, speed = s.uiTick, 0.32, 1
		}
		if snd != nil {
			p := snd.NewPlayer().SetVolume(volume * volScale).SetSpeed(speed)
			if ev == evWarnCharge || ev == evWarnBlast {
				p.SetPan(s.warnPan)
			}
			p.Play()
			s.active[s.activeN] = activeVoice{p: p, ev: ev, priority: prio}
			s.activeN++
			if ev == evWarnCharge {
				s.warnCD = 10 // minimum ~0.16s between rising windup cues
			}
		}
	}
}
