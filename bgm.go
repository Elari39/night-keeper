package main

import (
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"

	"github.com/egoist/mygo/audio"
)

// The soundtrack is synthesized from scratch and looped as PCM, so the single
// executable keeps carrying all audio without external files.
//
// Every note is painted into a circular sample buffer. Tails that cross the
// loop point wrap around to the beginning, which makes the full-buffer loop
// mathematically seamless instead of relying on a crossfade at the seam.

const bgmRate = 32000

type bgmStation int

const (
	bgmTitle bgmStation = iota
	bgmBattle
	bgmBoss
	bgmStationCount
)

func (s bgmStation) String() string {
	switch s {
	case bgmTitle:
		return "title"
	case bgmBattle:
		return "battle"
	case bgmBoss:
		return "boss"
	default:
		return "unknown"
	}
}

const (
	bgmTitleBPM   = 72.0
	bgmBattleBPM  = 104.0
	bgmBossBPM    = 132.0
	bgmTitleBars  = 16
	bgmBattleBars = 16
	bgmBossBars   = 24
)

type musicCue struct {
	station bgmStation
	gain    float64
	drums   bool // Boss phase-two "war drums" layer
}

// stageMusicStation maps an in-run stage/wave to its battle or boss loop.
func stageMusicStation(w *world) bgmStation {
	if w.stage >= 0 && w.stage < len(stageDefs) {
		wd := stageDefs[w.stage].waves
		if w.wave >= 0 && w.wave < len(wd) && wd[w.wave].boss {
			return bgmBoss
		}
	}
	return bgmBattle
}

// musicCueFor maps the game's logical state to a soundtrack cue. Upgrade and
// clear/victory/defeat duck the current stage bed in place instead of cutting
// to the title loop (which used to overlap the stage-clear/victory/defeat
// fanfares and restart title music from 0).
func musicCueFor(w *world, focused bool) musicCue {
	cue := musicCue{station: bgmBattle, gain: 1}
	switch w.state {
	case stateTitle, stateSetup:
		cue.station = bgmTitle
	case stateUpgrade:
		cue.station = bgmBattle
		cue.gain = 0.72
	case stateIntro:
		cue.station = bgmBattle // briefing stays on battle bed; boss theme starts on BeginBattle
	case stateBattle:
		cue.station = stageMusicStation(w)
	case stateStageClear:
		cue.station = stageMusicStation(w)
		cue.gain = 0.5
	case stateVictory:
		cue.station = stageMusicStation(w)
		cue.gain = 0.24
	case stateDefeat:
		cue.station = stageMusicStation(w)
		cue.gain = 0.22
	default:
		cue.station = bgmTitle
	}
	if w.state == stateBattle && w.paused {
		cue.gain = min(cue.gain, 0.32)
	}
	if !focused {
		cue.gain = min(cue.gain, 0.32)
	}
	// Aftermath states never keep war drums pounding under fanfares.
	if w.state == stateStageClear || w.state == stateVictory || w.state == stateDefeat {
		return cue
	}
	if cue.station == bgmBoss && w.state == stateBattle {
		for i := range w.enemies {
			e := &w.enemies[i]
			if enemySpecFor(e.kind).isBoss && e.hp > 0 && e.phase >= 2 {
				cue.drums = true
				break
			}
		}
	}
	return cue
}

// musicBuild is one finished soundtrack job sent from the synth goroutine.
type musicBuild struct {
	station bgmStation
	war     bool
	sound   *audio.Sound
}

// musicEngine owns the looping players and follows the logical cue stream.
// Long soundtrack synthesis happens on background goroutines so the window
// opens immediately; apply switches music in as soon as each piece is ready.
// Only the title and battle loops are built up front. The boss theme and its
// war-drums layer (about 22 MB of PCM) are synthesized the first time the boss
// station is actually requested, which keeps startup cheaper for every run
// that never reaches the final wave.
type musicEngine struct {
	tracks [bgmStationCount]*audio.Sound
	war    *audio.Sound
	built  chan musicBuild

	bossOnce      sync.Once
	bossRequested atomic.Bool

	current   *audio.Player
	warPlayer *audio.Player
	station   bgmStation
	started   bool

	baseVolume [bgmStationCount]float64
	warVolume  float64

	// Injected synth builders (default to the real synthesis functions).
	// Tests use tiny silent builders so state-machine tests run in milliseconds
	// and never trigger multi-megabyte PCM synthesis in -short or -race.
	buildTrack func(bgmStation) *audio.Sound
	buildWar   func() *audio.Sound

	// Last applied gain values avoid redundant SetVolume calls (which take the
	// audio mixer lock) every frame when volume has not changed.
	volInit     bool
	lastGain    float64
	lastWarGain float64
	volScale    float64 // master * BGM user volume (0..1), defaults to 1 until set
	volScaleSet bool

	// Bounded crossfade state (applied once per fixed Update step).
	retiring [8]retiringPlayer
	retireN  int
	fadeLeft int
}

const musicCrossfadeSteps = 24 // ~0.4 s at 60 Hz

type retiringPlayer struct {
	p        *audio.Player
	startVol float64
	left     int
}

func (m *musicEngine) pushRetiring(p *audio.Player) {
	if p == nil {
		return
	}
	if m.retireN >= len(m.retiring) {
		// Force-stop oldest fading player to keep fixed bounded slots.
		if m.retiring[0].p != nil {
			m.retiring[0].p.Stop()
		}
		copy(m.retiring[0:], m.retiring[1:m.retireN])
		m.retireN--
	}
	m.retiring[m.retireN] = retiringPlayer{p: p, startVol: p.Volume(), left: musicCrossfadeSteps}
	m.retireN++
}

func (m *musicEngine) stepRetiring() {
	n := 0
	for i := 0; i < m.retireN; i++ {
		r := m.retiring[i]
		r.left--
		if r.p == nil || r.left <= 0 {
			if r.p != nil {
				r.p.Stop()
			}
			continue
		}
		r.p.SetVolume(r.startVol * float64(r.left) / musicCrossfadeSteps)
		m.retiring[n] = r
		n++
	}
	m.retireN = n
}

func (m *musicEngine) setVolumeScale(v float64) {
	m.volScale = max(0, min(1, v))
	m.volScaleSet = true
}

func (m *musicEngine) effectiveVolumeScale() float64 {
	if m == nil || !m.volScaleSet {
		return 1
	}
	return m.volScale
}

func newMusicEngine() *musicEngine {
	return newMusicEngineWithBuilders(buildBGM, buildBossWarDrums)
}

func newMusicEngineWithBuilders(trackFn func(bgmStation) *audio.Sound, warFn func() *audio.Sound) *musicEngine {
	if trackFn == nil {
		trackFn = buildBGM
	}
	if warFn == nil {
		warFn = buildBossWarDrums
	}
	ch := make(chan musicBuild, bgmStationCount+1) // holds 2 initial + 2 boss jobs even if unpollled
	m := &musicEngine{
		built: ch,
		baseVolume: [bgmStationCount]float64{
			bgmTitle:  0.72,
			bgmBattle: 0.64,
			bgmBoss:   0.64,
		},
		warVolume:  0.40,
		buildTrack: trackFn,
		buildWar:   warFn,
	}
	go func(ch chan<- musicBuild, trackFn func(bgmStation) *audio.Sound) {
		ch <- musicBuild{station: bgmTitle, sound: trackFn(bgmTitle)}
		ch <- musicBuild{station: bgmBattle, sound: trackFn(bgmBattle)}
	}(ch, trackFn)
	return m
}

// requestBossBuild starts background synthesis of the boss theme and war
// drums the first time the boss station is requested. Subsequent calls are
// no-ops; the channel's buffer holds every build message even if nobody polls
// until later.
func (m *musicEngine) requestBossBuild() {
	m.bossOnce.Do(func() {
		m.bossRequested.Store(true)
		ch := m.built
		trackFn, warFn := m.buildTrack, m.buildWar
		go func() {
			ch <- musicBuild{station: bgmBoss, sound: trackFn(bgmBoss)}
			ch <- musicBuild{war: true, sound: warFn()}
		}()
	})
}

// poll collects any finished pieces without ever blocking the frame loop.
func (m *musicEngine) poll() {
	for {
		select {
		case b := <-m.built:
			if b.war {
				m.war = b.sound
			} else if b.station >= 0 && b.station < bgmStationCount {
				m.tracks[b.station] = b.sound
			}
		default:
			return
		}
	}
}

func (m *musicEngine) apply(cue musicCue, muted bool) {
	if m == nil {
		return
	}
	m.poll()
	gain := cue.gain * m.effectiveVolumeScale()
	if muted {
		gain = 0
	}
	wg := 0.0
	if cue.drums {
		wg = m.warVolume * gain
	}

	// Continue any in-progress crossfade-out players every fixed step.
	m.stepRetiring()

	// Apply volume/mute/ducking to current players BEFORE checking whether the
	// requested target track is ready (and outside fade-in ramps).
	if m.fadeLeft == 0 {
		if m.current != nil && m.started && (!m.volInit || gain != m.lastGain) {
			m.current.SetVolume(m.baseVolume[m.station] * gain)
		}
		if m.warPlayer != nil && m.started && (!m.volInit || wg != m.lastWarGain) {
			m.warPlayer.SetVolume(wg)
		}
	}
	m.lastGain = gain
	m.lastWarGain = wg

	// Do not burn CPU/memory synthesizing the ~22 MB boss PCM while muted.
	if cue.station == bgmBoss && !muted {
		m.requestBossBuild()
	}
	// Keep current piece (with updated volume above) while target synthesizes.
	if m.tracks[cue.station] == nil || (cue.station == bgmBoss && m.war == nil) {
		return
	}
	if !m.started || cue.station != m.station {
		crossfade := m.started && m.current != nil
		if crossfade {
			// Move old players to bounded crossfade-out list rather than hard stop.
			m.pushRetiring(m.current)
			m.pushRetiring(m.warPlayer)
			m.current = nil
			m.warPlayer = nil
		} else {
			m.stop()
		}
		m.station = cue.station
		m.started = true
		m.volInit = true
		startVol := m.baseVolume[m.station] * gain
		if crossfade {
			startVol = 0
			m.fadeLeft = musicCrossfadeSteps
		} else {
			m.fadeLeft = 0
		}
		m.current = m.tracks[m.station].NewPlayer().SetLoop(true).SetVolume(startVol)
		m.current.Play()
		if m.station == bgmBoss {
			m.warPlayer = m.war.NewPlayer().SetLoop(true).SetVolume(wg)
			if crossfade {
				m.warPlayer.SetVolume(0)
			}
			m.warPlayer.Play()
		}
	}
	// Step fade-in for a freshly crossfaded track (scaled by current mute/gain so
	// pressing M during a fade still silences immediately).
	if m.fadeLeft > 0 {
		m.fadeLeft--
		ratio := 1 - float64(m.fadeLeft)/musicCrossfadeSteps
		if m.current != nil {
			m.current.SetVolume(m.baseVolume[m.station] * gain * ratio)
		}
		if m.warPlayer != nil {
			m.warPlayer.SetVolume(wg * ratio)
		}
	}
}

func (m *musicEngine) stop() {
	if m.current != nil {
		m.current.Stop()
		m.current = nil
	}
	if m.warPlayer != nil {
		m.warPlayer.Stop()
		m.warPlayer = nil
	}
	for i := 0; i < m.retireN; i++ {
		if m.retiring[i].p != nil {
			m.retiring[i].p.Stop()
		}
		m.retiring[i] = retiringPlayer{}
	}
	m.retireN = 0
	m.fadeLeft = 0
	m.started = false
	m.volInit = false
}

// --- score and synthesis primitives ---------------------------------------

type score struct {
	bpm     float64
	beatSec float64
	n       int
	fpb     float64
	mix     []float32
	rng     *rand.Rand
}

func newScore(bpm float64, bars int, seed uint64) *score {
	beats := float64(bars * 4)
	n := int(math.Round(beats * 60 / bpm * bgmRate))
	return &score{
		bpm:     bpm,
		beatSec: 60 / bpm,
		n:       n,
		fpb:     float64(n) / beats,
		mix:     make([]float32, n*2),
		rng:     rand.New(rand.NewPCG(seed, seed^0xa0761d6478bd642f)),
	}
}

func panGains(pan float64) (float64, float64) {
	pan = max(-1, min(1, pan))
	a := (pan + 1) * math.Pi / 4
	return math.Cos(a), math.Sin(a)
}

func smooth01(x float64) float64 {
	x = clamp01(x)
	return x * x * (3 - 2*x)
}

func envelope(t, dur, attack, release float64) float64 {
	if t <= 0 || t >= dur {
		return 0
	}
	a, r := 1.0, 1.0
	if attack > 0 && t < attack {
		a = smooth01(t / attack)
	}
	if release > 0 && dur-t < release {
		r = smooth01((dur - t) / release)
	}
	return a * r
}

func (s *score) addVoice(startBeat, durBeats, pan, gain float64, voice func(t, dur float64) float64) {
	frames := int(math.Round(durBeats * s.fpb))
	if frames <= 0 {
		return
	}
	start := int(math.Round(startBeat * s.fpb))
	dur := float64(frames) / bgmRate
	gl, gr := panGains(pan)
	gl *= gain
	gr *= gain
	n := s.n
	for i := 0; i < frames; i++ {
		x := float32(voice(float64(i)/bgmRate, dur))
		idx := (start+i)%n + n
		idx %= n
		s.mix[idx*2] += x * float32(gl)
		s.mix[idx*2+1] += x * float32(gr)
	}
}

func (s *score) addBuffer(startBeat float64, buf []float32, pan, gain float64) {
	if len(buf) == 0 {
		return
	}
	start := int(math.Round(startBeat * s.fpb))
	gl, gr := panGains(pan)
	gl *= gain
	gr *= gain
	n := s.n
	for i, x := range buf {
		idx := (start+i)%n + n
		idx %= n
		s.mix[idx*2] += x * float32(gl)
		s.mix[idx*2+1] += x * float32(gr)
	}
}

// finish removes DC, normalizes loudness to targetRMS and softly limits the
// rare peaks. Limiting is memoryless, so the loop seam stays intact.
func (s *score) finish(targetRMS float64) []float32 {
	var sumL, sumR float64
	for i := 0; i < s.n; i++ {
		sumL += float64(s.mix[i*2])
		sumR += float64(s.mix[i*2+1])
	}
	meanL := sumL / float64(s.n)
	meanR := sumR / float64(s.n)
	var sumSq float64
	for i := 0; i < s.n; i++ {
		l := float64(s.mix[i*2]) - meanL
		r := float64(s.mix[i*2+1]) - meanR
		sumSq += l*l + r*r
	}
	rms := math.Sqrt(sumSq / float64(len(s.mix)))
	g := targetRMS / max(rms, 1e-9)
	for i, v := range s.mix {
		mean := meanL
		if i%2 == 1 {
			mean = meanR
		}
		x := (float64(v) - mean) * g
		sign := 1.0
		if x < 0 {
			sign, x = -1, -x
		}
		if x > 0.72 {
			x = 0.72 + 0.24*math.Tanh((x-0.72)/0.24)
		}
		s.mix[i] = float32(sign * x)
	}
	return s.mix
}

// --- instruments -----------------------------------------------------------

func makePadVoice(freq, attack, release, cutoff, phase float64) func(t, dur float64) float64 {
	var ph, lp float64
	return func(t, dur float64) float64 {
		ph += freq / bgmRate
		if ph >= 1 {
			ph -= 1
		}
		tri := 4*math.Abs(ph-0.5) - 1
		saw := 2*ph - 1
		lp += (saw - lp) * cutoff
		lfo := 1 + 0.055*math.Sin(2*math.Pi*0.19*t+phase)
		return (0.68*tri + 0.32*lp) * lfo * envelope(t, dur, attack, release)
	}
}

// pad adds the same chord tone twice, slightly detuned and panned apart.
func (s *score) pad(beat, durBeats float64, midi int, gain, attackSec, releaseSec, cutoff, phase float64) {
	f := midiHz(midi)
	for k, pan := range []float64{-0.56, 0.56} {
		det := []float64{0.9965, 1.0035}[k]
		s.addVoice(beat, durBeats, pan, gain*0.5, makePadVoice(f*det, attackSec, releaseSec, cutoff, phase+float64(k)*1.9))
	}
}

func makeChoirVoice(freq, seed, idx float64) func(t, dur float64) float64 {
	var ph float64
	vibRate := 4.55 + 0.27*idx
	vibPhase := idx * 1.7
	return func(t, dur float64) float64 {
		vib := 1 + 0.0065*math.Sin(2*math.Pi*vibRate*t+vibPhase)*min(t/0.55, 1)
		ph += freq * vib / bgmRate
		if ph >= 1 {
			ph -= 1
		}
		w := 2 * math.Pi * ph
		x := math.Sin(w) + 0.32*math.Sin(2*w+0.3) + 0.14*math.Sin(3*w) + 0.06*math.Sin(4*w)
		return x * 0.55 * envelope(t, dur, 0.38, 0.6)
	}
}

func (s *score) choir(beat, durBeats float64, midi int, gain float64) {
	f := midiHz(midi)
	for k, pan := range []float64{-0.64, 0.0, 0.64} {
		det := 1 + (float64(k)-1)*0.0045
		s.addVoice(beat, durBeats, pan, gain/3, makeChoirVoice(f*det, 0, float64(k)))
	}
}

type leadStyle int

const (
	leadSoft leadStyle = iota
	leadBright
	leadReed
)

func makeLeadVoice(freq, dur float64, style leadStyle, seed uint64) func(t, dur float64) float64 {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	var ph, lp, nprev float64
	var vibRate, vibDepth, breath, scoop, attack, release, h2, h3 float64
	switch style {
	case leadBright:
		vibRate, vibDepth, breath, scoop, attack, release, h2, h3 = 5.55, 0.0045, 0.13, 0.006, 0.026, 0.08, 0.26, 0.11
	case leadReed:
		vibRate, vibDepth, breath, scoop, attack, release, h2, h3 = 5.85, 0.0085, 0.035, 0.008, 0.055, 0.10, 0.12, 0.04
	default:
		vibRate, vibDepth, breath, scoop, attack, release, h2, h3 = 4.75, 0.0062, 0.085, 0.004, 0.085, 0.16, 0.15, 0.055
	}
	return func(t, d float64) float64 {
		vib := 1 + vibDepth*math.Sin(2*math.Pi*vibRate*t)*min(t/0.35, 1)
		ph += freq * (1 + scoop*math.Exp(-t*22)) * vib / bgmRate
		if ph >= 1 {
			ph -= 1
		}
		w := 2 * math.Pi * ph
		var x float64
		if style == leadReed {
			saw := 2*ph - 1
			lp += (saw - lp) * 0.22
			x = 0.40*saw + 0.42*lp + 0.38*math.Sin(w) + 0.10*math.Sin(2*w)
		} else {
			x = math.Sin(w) + h2*math.Sin(2*w+0.4) + h3*math.Sin(3*w+0.2)
		}
		n := rng.Float64()*2 - 1
		air := n - 0.7*nprev
		nprev = n
		x += air * breath
		return x * envelope(t, d, attack, release)
	}
}

func (s *score) lead(beat float64, midi int, durBeats, gain, pan float64, style leadStyle, echoBeats, echoGain float64) {
	dur := durBeats * s.beatSec
	f := midiHz(midi)
	seed := s.rng.Uint64()
	s.addVoice(beat, durBeats, pan, gain, makeLeadVoice(f, dur, style, seed))
	if echoGain > 0 {
		s.addVoice(beat+echoBeats, durBeats, -pan*0.65, gain*echoGain, makeLeadVoice(f, dur, style, seed^0xda942042e4dd58b5))
	}
}

func normalizePCM(buf []float32, peak float64) {
	var p float64
	for _, v := range buf {
		if a := math.Abs(float64(v)); a > p {
			p = a
		}
	}
	if p < 1e-9 {
		return
	}
	k := float32(peak / p)
	for i := range buf {
		buf[i] *= k
	}
}

func fadeEdges(buf []float32, fadeIn, fadeOut int) {
	fadeIn = min(fadeIn, len(buf)/2)
	for i := 0; i < fadeIn; i++ {
		buf[i] *= float32(i) / float32(fadeIn)
	}
	fadeOut = min(fadeOut, len(buf)/2)
	for i := 0; i < fadeOut; i++ {
		buf[len(buf)-1-i] *= float32(i) / float32(fadeOut)
	}
}

// makePluckBuffer is a Karplus-Strong string. bright is the excitation
// low-pass (higher = sharper), and t60 is roughly how long the string rings.
func makePluckBuffer(freq, dur, bright, t60 float64, seed uint64) []float32 {
	period := max(2, int(math.Round(bgmRate/freq)))
	rng := rand.New(rand.NewPCG(seed, seed^0x2545f4914f6cdd1d))
	line := make([]float64, period)
	var lp, mean float64
	for i := range line {
		n := rng.Float64()*2 - 1
		lp += (n - lp) * bright
		line[i] = lp
		mean += lp
	}
	mean /= float64(period)
	for i := range line {
		line[i] -= mean
	}
	fb := math.Pow(10, -3/(t60*freq))
	n := max(1, int(math.Round(dur*bgmRate)))
	out := make([]float32, n)
	idx := 0
	for i := range out {
		cur := line[idx]
		out[i] = float32(cur)
		nxt := line[(idx+1)%period]
		line[idx] = (0.5*cur + 0.5*nxt) * fb
		idx++
		if idx == period {
			idx = 0
		}
	}
	normalizePCM(out, 0.9)
	fadeEdges(out, int(0.0015*bgmRate), int(0.028*bgmRate))
	return out
}

func (s *score) pluck(beat float64, midi int, ringBeats, pan, gain, bright, t60, echoBeats, echoGain float64) {
	if ringBeats <= 0 {
		ringBeats = 0.9
	}
	buf := makePluckBuffer(midiHz(midi), ringBeats*s.beatSec, bright, t60, s.rng.Uint64())
	s.addBuffer(beat, buf, pan, gain)
	if echoBeats > 0 && echoGain > 0 {
		s.addBuffer(beat+echoBeats, buf, -pan*0.7, gain*echoGain)
	}
}

type bassStyle int

const (
	bassSoft bassStyle = iota
	bassPulse
	bassGrowl
)

func makeBassVoice(freq float64, style bassStyle) func(t, dur float64) float64 {
	var ph, lp float64
	coeff, attack, release := 0.1, 0.02, 0.12
	switch style {
	case bassPulse:
		coeff, attack, release = 0.18, 0.008, 0.05
	case bassGrowl:
		coeff, attack, release = 0.36, 0.006, 0.045
	}
	return func(t, dur float64) float64 {
		ph += freq / bgmRate
		if ph >= 1 {
			ph -= 1
		}
		w := 2 * math.Pi * ph
		sub := math.Sin(w)
		saw := 2*ph - 1
		lp += (saw - lp) * coeff
		var x float64
		switch style {
		case bassSoft:
			x = 0.9*sub + 0.12*math.Sin(2*w) + 0.05*lp
		case bassPulse:
			x = 0.62*sub + 0.55*lp + 0.08*math.Sin(2*w)
		default:
			x = 0.55*sub + 0.70*lp + 0.10*math.Sin(2*w)
		}
		return x * envelope(t, dur, attack, release)
	}
}

func (s *score) bass(beat float64, midi int, durBeats, gain float64, style bassStyle) {
	s.addVoice(beat, durBeats, 0, gain, makeBassVoice(midiHz(midi), style))
}

func makeStringVoice(freq, bright float64) func(t, dur float64) float64 {
	var ph, lp float64
	return func(t, dur float64) float64 {
		ph += freq / bgmRate
		if ph >= 1 {
			ph -= 1
		}
		saw := 2*ph - 1
		lp += (saw - lp) * bright
		env := min(t/0.007, 1) * math.Exp(-t*9) * smooth01((dur-t)/0.03)
		return (0.42*saw + 0.58*lp) * env
	}
}

func (s *score) stringsPulse(beat float64, midi int, durBeats, pan, gain, bright float64) {
	s.addVoice(beat, durBeats, pan, gain, makeStringVoice(midiHz(midi), bright))
}

func (s *score) bell(beat float64, midi int, ringBeats, pan, gain, decay, bright float64) {
	freq := midiHz(midi)
	ratios := [6]float64{1, 2.0, 3.01, 4.17, 5.43, 6.8}
	gains := [6]float64{1, 0.46, 0.30 * bright, 0.22 * bright, 0.14 * bright, 0.08 * bright}
	decs := [6]float64{1, 1.55, 2.2, 3.0, 4.0, 5.2}
	n := int(math.Round(ringBeats * s.beatSec * bgmRate))
	buf := make([]float32, n)
	for i := range buf {
		t := float64(i) / bgmRate
		var x float64
		for k := range ratios {
			x += gains[k] * math.Sin(2*math.Pi*freq*ratios[k]*t+float64(k)*0.7) * math.Exp(-t*decay*decs[k])
		}
		buf[i] = float32(x * min(t/0.005, 1))
	}
	normalizePCM(buf, 0.88)
	fadeEdges(buf, int(0.002*bgmRate), int(0.05*bgmRate))
	s.addBuffer(beat, buf, pan, gain)
}

func (s *score) riser(beat, durBeats, gain float64) {
	frames := int(math.Round(durBeats * s.fpb))
	if frames <= 0 {
		return
	}
	rng := rand.New(rand.NewPCG(s.rng.Uint64(), 0x94d049bb133111eb))
	buf := make([]float32, frames)
	var lp, phase float64
	for i := range buf {
		t := float64(i) / float64(frames)
		n := rng.Float64()*2 - 1
		lp += (n - lp) * 0.035
		hp := n - lp
		phase += 2 * math.Pi * (150 + 240*t) / bgmRate
		env := t * t
		buf[i] = float32((0.38*hp + 0.25*math.Sin(phase)) * env)
	}
	fadeEdges(buf, 16, int(0.06*bgmRate))
	normalizePCM(buf, 0.72)
	s.addBuffer(beat, buf, 0, gain)
}

// --- percussion bank -------------------------------------------------------

type drumKind int

const (
	drumLow drumKind = iota
	drumMid
	drumHigh
	drumKick
	drumRim
	drumShaker
	drumGong
	drumCount
)

type drumBank struct {
	buf [drumCount][]float32
}

var (
	drumBankOnce sync.Once
	globalDrums  *drumBank
)

func getDrumBank() *drumBank {
	drumBankOnce.Do(func() {
		b := &drumBank{}
		b.buf[drumLow] = taikoBuffer(62, 0.52, 8.0, 0.45, 11)
		b.buf[drumMid] = taikoBuffer(88, 0.38, 11.0, 0.55, 23)
		b.buf[drumHigh] = taikoBuffer(128, 0.28, 14.0, 0.65, 37)
		b.buf[drumKick] = kickBuffer(96, 44, 0.38, 10.0, 53)
		b.buf[drumRim] = rimBuffer(790, 1340, 0.11, 71)
		b.buf[drumShaker] = shakerBuffer(0.085, 97)
		b.buf[drumGong] = gongBuffer(67, 3.2, 139)
		globalDrums = b
	})
	return globalDrums
}

func taikoBuffer(freq, dur, decay, click float64, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed*17+3))
	n := int(dur * bgmRate)
	out := make([]float32, n)
	var phase float64
	for i := range out {
		t := float64(i) / bgmRate
		f := freq * (1 + 0.55*math.Exp(-t*30))
		phase += 2 * math.Pi * f / bgmRate
		env := min(t/0.002, 1) * math.Exp(-t*decay)
		body := math.Sin(phase) * env
		over := 0.34 * math.Sin(phase*1.58+0.7) * math.Exp(-t*decay*2.4)
		skin := (rng.Float64()*2 - 1) * math.Exp(-t*70) * click
		out[i] = float32(body + over + skin)
	}
	normalizePCM(out, 0.95)
	fadeEdges(out, 8, int(0.02*bgmRate))
	return out
}

func kickBuffer(start, end, dur, decay float64, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed^0x51ed270b))
	n := int(dur * bgmRate)
	out := make([]float32, n)
	var phase float64
	for i := range out {
		t := float64(i) / bgmRate
		f := end + (start-end)*math.Exp(-t*28)
		phase += 2 * math.Pi * f / bgmRate
		env := min(t/0.002, 1) * math.Exp(-t*decay)
		click := (rng.Float64()*2 - 1) * math.Exp(-t*120) * 0.35
		out[i] = float32(math.Sin(phase)*env + click)
	}
	normalizePCM(out, 0.95)
	fadeEdges(out, 6, int(0.025*bgmRate))
	return out
}

func rimBuffer(f1, f2, dur float64, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed^0x7f4a7c15))
	n := int(dur * bgmRate)
	out := make([]float32, n)
	for i := range out {
		t := float64(i) / bgmRate
		x := 0.62*math.Sin(2*math.Pi*f1*t)*math.Exp(-t*75) +
			0.46*math.Sin(2*math.Pi*f2*t)*math.Exp(-t*96) +
			(rng.Float64()*2-1)*math.Exp(-t*160)*0.45
		out[i] = float32(x * min(t/0.001, 1))
	}
	normalizePCM(out, 0.9)
	fadeEdges(out, 4, int(0.012*bgmRate))
	return out
}

func shakerBuffer(dur float64, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b9))
	n := int(dur * bgmRate)
	out := make([]float32, n)
	var prev float64
	for i := range out {
		t := float64(i) / bgmRate
		nz := rng.Float64()*2 - 1
		hp := nz - 0.82*prev
		prev = nz
		env := min(t/0.008, 1) * math.Exp(-t*58)
		out[i] = float32(hp * env * 0.52)
	}
	normalizePCM(out, 0.8)
	fadeEdges(out, 8, int(0.012*bgmRate))
	return out
}

func gongBuffer(freq, dur float64, seed uint64) []float32 {
	rng := rand.New(rand.NewPCG(seed, seed^0xd6e8feb86659fd93))
	n := int(dur * bgmRate)
	out := make([]float32, n)
	ratios := [8]float64{1, 1.48, 2.02, 2.73, 3.56, 4.41, 5.53, 6.8}
	gains := [8]float64{1, 0.55, 0.45, 0.32, 0.22, 0.16, 0.10, 0.07}
	decs := [8]float64{0.85, 1.0, 1.3, 1.6, 2.0, 2.5, 3.0, 3.6}
	var phases [8]float64
	for i := range phases {
		phases[i] = float64(i) * 0.63
	}
	for i := range out {
		t := float64(i) / bgmRate
		var x float64
		for k := range ratios {
			// A slow beating detune keeps the metallic shimmer alive.
			f := float64(freq) * ratios[k] * (1 + 0.0015*math.Sin(2*math.Pi*0.7*t+phases[k]))
			x += gains[k] * math.Sin(2*math.Pi*f*t+phases[k]) * math.Exp(-t*decs[k])
		}
		x += (rng.Float64()*2 - 1) * math.Exp(-t*24) * 0.6
		out[i] = float32(x * min(t/0.005, 1))
	}
	normalizePCM(out, 0.92)
	fadeEdges(out, int(0.003*bgmRate), int(0.08*bgmRate))
	return out
}

func (s *score) hit(kind drumKind, beat, gain, pan float64) {
	s.addBuffer(beat, getDrumBank().buf[kind], pan, gain)
}

// --- compositions ----------------------------------------------------------

type noteEvent struct {
	bar       int
	beat, dur float64
	midi      int
}

func titleEvents() []noteEvent {
	return []noteEvent{
		// A: 长夜将明
		{0, 0, 2, 74}, {0, 2, 1, 69}, {0, 3, 1, 72},
		{1, 0, 1.5, 74}, {1, 1.5, 0.5, 72}, {1, 2, 2, 69},
		{2, 0, 1, 65}, {2, 1, 1, 67}, {2, 2, 1.5, 69}, {2, 3.5, 0.5, 72},
		{3, 0, 2, 74}, {3, 2, 1, 72}, {3, 3, 1, 69},
		{4, 0, 1, 74}, {4, 1, 1, 77}, {4, 2, 1.5, 81}, {4, 3.5, 0.5, 79},
		{5, 0, 1, 77}, {5, 1, 1, 74}, {5, 2, 2, 72},
		{6, 0, 1, 67}, {6, 1, 1, 69}, {6, 2, 1, 72}, {6, 3, 1, 74},
		{7, 0, 3.2, 69},
		// B: 灯影与水光
		{8, 0, 1, 69}, {8, 1, 1, 72}, {8, 2, 1, 77}, {8, 3, 1, 79},
		{9, 0, 1, 81}, {9, 1, 1, 79}, {9, 2, 1, 76}, {9, 3, 1, 72},
		{10, 0, 2, 74}, {10, 2, 1, 77}, {10, 3, 1, 74},
		{11, 0, 1, 72}, {11, 1, 1, 74}, {11, 2, 2, 69},
		{12, 0, 1, 69}, {12, 1, 1, 72}, {12, 2, 1, 74}, {12, 3, 1, 72},
		{13, 0, 1.5, 69}, {13, 1.5, 0.5, 67}, {13, 2, 1, 76}, {13, 3, 1, 72},
		{14, 0, 1, 67}, {14, 1, 1, 69}, {14, 2, 1, 72}, {14, 3, 1, 74},
		{15, 0, 3.2, 69},
	}
}

func composeTitle(s *score) {
	chords := [16][]int{
		{50, 57, 62, 65, 69}, {46, 53, 62, 65, 69}, {41, 48, 57, 64, 65}, {48, 55, 62, 64, 67},
		{50, 57, 62, 65, 69}, {46, 53, 62, 65, 69}, {43, 50, 58, 62, 65}, {45, 52, 57, 62, 64},
		{41, 48, 57, 64, 65}, {48, 55, 62, 64, 67}, {50, 57, 62, 65, 69}, {46, 53, 62, 65, 69},
		{41, 48, 57, 64, 65}, {48, 55, 62, 64, 67}, {43, 50, 58, 62, 65}, {45, 52, 57, 62, 64},
	}
	roots := [16]int{38, 34, 41, 36, 38, 34, 43, 45, 41, 36, 38, 34, 41, 36, 43, 45}
	patterns := [2][8]int{
		{0, 2, 1, 3, 2, 4, 3, 2},
		{0, 1, 2, 3, 4, 3, 2, 1},
	}
	for bar, ch := range chords {
		base := float64(bar * 4)
		for i := 1; i < len(ch); i++ {
			s.pad(base, 4.15, ch[i], 0.052, 0.65, 1.05, 0.095, float64(i)*0.7)
		}
		s.pad(base, 4.15, ch[len(ch)-1]+12, 0.016, 0.95, 1.2, 0.07, 1.3)
		s.bass(base, roots[bar], 3.85, 0.145, bassSoft)

		pool := [6]int{ch[1], ch[2], ch[3], ch[4], ch[3] + 12, ch[4] + 12}
		sparse := bar == 0 || bar == 1 || bar == 15
		pat := patterns[bar%2]
		for step := 0; step < 8; step++ {
			if sparse && step%2 == 1 {
				continue
			}
			vel := 0.082
			if step%4 == 0 {
				vel = 0.104
			}
			s.pluck(base+float64(step)*0.5, pool[pat[step]], 0.95, -0.22+0.11*float64(step%3), vel, 0.52, 2.5, 0.75, 0.23)
		}
	}
	bells := []noteEvent{
		{0, 0, 0, 74}, {1, 2, 0, 81}, {3, 0, 0, 74}, {5, 0, 0, 77},
		{7, 0, 0, 79}, {9, 0, 0, 81}, {11, 0, 0, 77}, {13, 0, 0, 76}, {15, 0, 0, 81},
	}
	for i, b := range bells {
		pan := -0.3
		if i%2 == 0 {
			pan = 0.3
		}
		s.bell(float64(b.bar*4)+b.beat, b.midi, 3.6, pan, 0.058, 0.85, 0.7)
	}
	for i, n := range titleEvents() {
		pan := 0.0
		if i%2 == 0 {
			pan = -0.05
		}
		s.lead(float64(n.bar*4)+n.beat, n.midi, n.dur, 0.18, pan, leadSoft, 0.75, 0.22)
	}
}

func battleEvents() []noteEvent {
	return []noteEvent{
		// A
		{0, 0, 1, 76}, {0, 1, 0.5, 79}, {0, 1.5, 0.5, 81}, {0, 2, 0.5, 79}, {0, 2.5, 0.5, 76}, {0, 3, 0.5, 74}, {0, 3.5, 0.5, 76},
		{1, 0, 0.5, 72}, {1, 0.5, 0.5, 74}, {1, 1, 1, 76}, {1, 2, 1, 79}, {1, 3, 1, 76},
		{2, 0, 0.5, 79}, {2, 0.5, 0.5, 81}, {2, 1, 0.5, 79}, {2, 1.5, 0.5, 76}, {2, 2, 1, 74}, {2, 3, 1, 72},
		{3, 0, 1, 74}, {3, 1, 0.5, 76}, {3, 1.5, 0.5, 79}, {3, 2, 1, 81}, {3, 3, 0.5, 79}, {3, 3.5, 0.5, 76},
		{4, 0, 1, 81}, {4, 1, 0.5, 84}, {4, 1.5, 0.5, 81}, {4, 2, 0.5, 79}, {4, 2.5, 0.5, 76}, {4, 3, 0.5, 79}, {4, 3.5, 0.5, 81},
		{5, 0, 0.5, 76}, {5, 0.5, 0.5, 74}, {5, 1, 1, 72}, {5, 2, 0.5, 74}, {5, 2.5, 0.5, 76}, {5, 3, 1, 79},
		{6, 0, 0.5, 74}, {6, 0.5, 0.5, 76}, {6, 1, 0.5, 79}, {6, 1.5, 0.5, 81}, {6, 2, 1, 79}, {6, 3, 1, 76},
		{7, 0, 0.5, 76}, {7, 0.5, 0.5, 74}, {7, 1, 1, 76}, {7, 2, 2, 81},
		// B
		{8, 0, 0.5, 81}, {8, 0.5, 0.5, 79}, {8, 1, 1, 76}, {8, 2, 1, 72}, {8, 3, 0.5, 74}, {8, 3.5, 0.5, 76},
		{9, 0, 0.5, 74}, {9, 0.5, 0.5, 76}, {9, 1, 1, 79}, {9, 2, 1, 81}, {9, 3, 0.5, 79}, {9, 3.5, 0.5, 76},
		{10, 0, 0.5, 76}, {10, 0.5, 0.5, 79}, {10, 1, 1, 81}, {10, 2, 0.5, 79}, {10, 2.5, 0.5, 76}, {10, 3, 1, 74},
		{11, 0, 0.5, 76}, {11, 0.5, 0.5, 74}, {11, 1, 0.5, 72}, {11, 1.5, 0.5, 74}, {11, 2, 1, 76}, {11, 3, 1, 69},
		{12, 0, 0.5, 72}, {12, 0.5, 0.5, 74}, {12, 1, 0.5, 76}, {12, 1.5, 0.5, 79}, {12, 2, 1, 81}, {12, 3, 0.5, 79}, {12, 3.5, 0.5, 76},
		{13, 0, 1, 74}, {13, 1, 0.5, 76}, {13, 1.5, 0.5, 79}, {13, 2, 0.5, 81}, {13, 2.5, 0.5, 79}, {13, 3, 1, 76},
		{14, 0, 0.5, 81}, {14, 0.5, 0.5, 79}, {14, 1, 0.5, 76}, {14, 1.5, 0.5, 74}, {14, 2, 1, 76}, {14, 3, 1, 79},
		{15, 0, 0.5, 76}, {15, 0.5, 0.5, 74}, {15, 1, 1, 76}, {15, 2, 2, 81},
	}
}

func composeBattle(s *score) {
	chords := [16][]int{
		{45, 52, 57, 60, 64}, {41, 48, 53, 57, 60}, {48, 55, 60, 64, 67}, {43, 50, 55, 59, 62},
		{45, 52, 57, 60, 64}, {41, 48, 53, 57, 60}, {43, 50, 55, 59, 62}, {45, 52, 57, 60, 64},
		{41, 48, 53, 57, 60}, {43, 50, 55, 59, 62}, {40, 47, 52, 55, 59}, {45, 52, 57, 60, 64},
		{41, 48, 53, 57, 60}, {43, 50, 55, 59, 62}, {45, 52, 57, 60, 64}, {45, 52, 57, 60, 64},
	}
	p1a := [16]int{0, 2, 1, 3, 2, 1, 3, 2, 0, 2, 1, 3, 4, 3, 2, 1}
	p1b := [16]int{0, 1, 2, 3, 2, 3, 1, 2, 0, 2, 3, 1, 4, 2, 3, 2}
	p2a := [16]int{0, 1, 2, 3, 4, 3, 2, 3, 0, 1, 2, 3, 5, 4, 3, 2}
	p2b := [16]int{0, 2, 1, 3, 4, 2, 3, 1, 0, 2, 1, 3, 5, 3, 4, 2}
	bassPat := [8]int{0, 0, 12, 0, 0, 0, 12, 7}

	for bar, ch := range chords {
		base := float64(bar * 4)
		bSection := bar >= 8
		for i := 1; i < len(ch); i++ {
			s.pad(base, 4.12, ch[i], 0.043, 0.2, 0.55, 0.2, float64(i)*0.8)
		}
		s.pad(base, 4.12, ch[len(ch)-1]+12, 0.014, 0.35, 0.65, 0.16, 1.1)
		if bSection {
			s.choir(base, 4.05, ch[3], 0.026)
			s.choir(base, 4.05, ch[4], 0.024)
		}

		root := ch[0]
		for i, off := range bassPat {
			g := 0.105
			if i == 0 || i == 4 {
				g = 0.135
			} else if off == 12 {
				g = 0.088
			}
			s.bass(base+float64(i)*0.5, root+off, 0.42, g, bassPulse)
		}

		pool := [6]int{ch[1], ch[2], ch[3], ch[4], ch[4] + 12, ch[3] + 12}
		pat := p1a
		if bSection {
			if bar%2 == 0 {
				pat = p2a
			} else {
				pat = p2b
			}
		} else if bar%2 == 1 {
			pat = p1b
		}
		for step, idx := range pat {
			g := 0.086
			if step%4 == 0 {
				g = 0.106
			} else if step%2 == 1 {
				g = 0.068
			}
			pan := -0.26 + 0.12*float64(step%3)
			s.pluck(base+float64(step)*0.25, pool[idx], 0.38, pan, g, 0.78, 1.25, 0.5, 0.18)
		}

		fill := bar == 3 || bar == 7 || bar == 11 || bar == 15
		s.battleGroove(base, fill, bSection)
	}
	s.hit(drumGong, 0, 0.36, 0.1)
	s.hit(drumGong, 32, 0.32, -0.15)
	for i, n := range battleEvents() {
		pan := 0.06
		if i%2 == 1 {
			pan = -0.06
		}
		s.lead(float64(n.bar*4)+n.beat, n.midi, n.dur, 0.185, pan, leadBright, 0.45, 0.16)
	}
}

func (s *score) battleGroove(base float64, fill, bSection bool) {
	s.hit(drumKick, base, 0.8, 0)
	s.hit(drumKick, base+2, 0.68, 0)
	s.hit(drumLow, base, 0.72, 0)
	s.hit(drumLow, base+1.5, 0.42, -0.12)
	s.hit(drumMid, base+2, 0.68, 0.14)
	s.hit(drumMid, base+2.5, 0.38, -0.1)
	s.hit(drumLow, base+3, 0.58, 0.05)
	s.hit(drumMid, base+3.5, 0.4, 0.18)
	s.hit(drumRim, base+0.5, 0.26, -0.25)
	s.hit(drumRim, base+1.0, 0.32, 0.25)
	s.hit(drumRim, base+3.25, 0.26, -0.22)
	if bSection {
		s.hit(drumHigh, base+0.75, 0.34, 0.25)
		s.hit(drumHigh, base+2.75, 0.3, -0.25)
	}
	for i := 0; i < 16; i++ {
		g := 0.10
		if i%4 == 0 {
			g = 0.17
		} else if i%2 == 0 {
			g = 0.13
		}
		pan := 0.22
		if i%2 == 1 {
			pan = -0.22
		}
		s.hit(drumShaker, base+float64(i)*0.25, g, pan)
	}
	if fill {
		kinds := [4]drumKind{drumHigh, drumMid, drumHigh, drumMid}
		for i, k := range kinds {
			s.hit(k, base+3.0+float64(i)*0.25, 0.34+0.09*float64(i), 0.12-0.08*float64(i))
		}
	}
}

func bossEventsA() []noteEvent {
	return []noteEvent{
		{0, 0, 1.5, 62}, {0, 1.5, 0.5, 65}, {0, 2, 1, 69}, {0, 3, 1, 67},
		{1, 0, 0.5, 69}, {1, 0.5, 0.5, 67}, {1, 1, 1, 65}, {1, 2, 2, 62},
		{2, 0, 1, 65}, {2, 1, 0.5, 67}, {2, 1.5, 0.5, 69}, {2, 2, 2, 74},
		{3, 0, 1, 72}, {3, 1, 0.5, 69}, {3, 1.5, 0.5, 67}, {3, 2, 1, 64}, {3, 3, 1, 69},
		{4, 0, 1, 62}, {4, 1, 0.5, 65}, {4, 1.5, 0.5, 67}, {4, 2, 1, 69}, {4, 3, 1, 72},
		{5, 0, 0.5, 69}, {5, 0.5, 0.5, 67}, {5, 1, 0.5, 65}, {5, 1.5, 0.5, 64}, {5, 2, 2, 62},
		{6, 0, 1, 67}, {6, 1, 1, 70}, {6, 2, 0.5, 69}, {6, 2.5, 0.5, 67}, {6, 3, 1, 62},
		{7, 0, 1, 64}, {7, 1, 0.5, 67}, {7, 1.5, 0.5, 69}, {7, 2, 2, 69},
	}
}

func bossEventsB() []noteEvent {
	return []noteEvent{
		{8, 0, 0.5, 65}, {8, 0.5, 0.5, 67}, {8, 1, 1, 69}, {8, 2, 1, 74}, {8, 3, 1, 72},
		{9, 0, 1, 76}, {9, 1, 0.5, 74}, {9, 1.5, 0.5, 72}, {9, 2, 1, 67}, {9, 3, 1, 72},
		{10, 0, 1, 74}, {10, 1, 0.5, 72}, {10, 1.5, 0.5, 69}, {10, 2, 1, 65}, {10, 3, 1, 69},
		{11, 0, 0.5, 67}, {11, 0.5, 0.5, 69}, {11, 1, 1, 74}, {11, 2, 0.5, 76}, {11, 2.5, 0.5, 74}, {11, 3, 1, 69},
		{12, 0, 1, 70}, {12, 1, 0.5, 74}, {12, 1.5, 0.5, 77}, {12, 2, 1.5, 77}, {12, 3.5, 0.5, 74},
		{13, 0, 0.5, 72}, {13, 0.5, 0.5, 74}, {13, 1, 1, 76}, {13, 2, 1, 79}, {13, 3, 1, 76},
		{14, 0, 0.5, 69}, {14, 0.5, 0.5, 72}, {14, 1, 1, 76}, {14, 2, 0.5, 74}, {14, 2.5, 0.5, 72}, {14, 3, 1, 69},
		{15, 0, 1, 76}, {15, 1, 0.5, 74}, {15, 1.5, 0.5, 72}, {15, 2, 2, 69},
	}
}

func bossEventsC() []noteEvent {
	return []noteEvent{
		{16, 0, 1, 74}, {16, 1, 0.5, 72}, {16, 1.5, 0.5, 69}, {16, 2, 1, 74}, {16, 3, 1, 77},
		{17, 0, 0.5, 69}, {17, 0.5, 0.5, 72}, {17, 1, 1, 77}, {17, 2, 0.5, 79}, {17, 2.5, 0.5, 77}, {17, 3, 1, 72},
		{18, 0, 1, 74}, {18, 1, 0.5, 77}, {18, 1.5, 0.5, 74}, {18, 2, 1, 70}, {18, 3, 1, 74},
		{19, 0, 0.5, 72}, {19, 0.5, 0.5, 76}, {19, 1, 1, 81}, {19, 2, 0.5, 79}, {19, 2.5, 0.5, 76}, {19, 3, 1, 74},
		{20, 0, 1.5, 74}, {20, 1.5, 0.5, 77}, {20, 2, 1, 81}, {20, 3, 1, 79},
		{21, 0, 0.5, 77}, {21, 0.5, 0.5, 76}, {21, 1, 1, 74}, {21, 2, 1, 72}, {21, 3, 1, 69},
		{22, 0, 0.5, 79}, {22, 0.5, 0.5, 77}, {22, 1, 1, 74}, {22, 2, 1, 70}, {22, 3, 1, 74},
		{23, 0, 1, 76}, {23, 1, 0.5, 74}, {23, 1.5, 0.5, 72}, {23, 2, 2, 69},
	}
}

func composeBoss(s *score) {
	dm := []int{38, 50, 57, 62, 65, 69}
	bb := []int{34, 46, 53, 58, 62, 65}
	am := []int{33, 45, 52, 57, 60, 64}
	gm := []int{31, 43, 50, 55, 58, 62}
	cc := []int{36, 48, 55, 60, 64, 67}
	ff := []int{41, 48, 53, 57, 60, 65}
	chords := [24][]int{
		dm, dm, bb, am, dm, dm, gm, am,
		bb, cc, dm, dm, bb, cc, am, am,
		dm, ff, bb, am, dm, ff, gm, am,
	}
	p1a := [16]int{0, 2, 1, 3, 2, 1, 3, 2, 0, 2, 1, 3, 4, 3, 2, 1}
	p1b := [16]int{0, 1, 2, 3, 2, 3, 1, 2, 0, 2, 3, 1, 4, 2, 3, 2}
	p2a := [16]int{0, 1, 2, 3, 4, 3, 2, 3, 0, 1, 2, 3, 5, 4, 3, 2}
	p2b := [16]int{0, 2, 1, 3, 4, 2, 3, 1, 0, 2, 1, 3, 5, 3, 4, 2}
	bassPat := [16]int{0, 0, 12, 0, 0, 0, 0, 12, 0, 0, 12, 0, 0, 7, 12, 7}
	stringPat := [8]int{0, 2, 1, 2, 0, 2, 1, 3}

	for bar, ch := range chords {
		base := float64(bar * 4)
		late := bar >= 8
		for i := 1; i < len(ch); i++ {
			s.pad(base, 4.12, ch[i], 0.041, 0.24, 0.62, 0.155, float64(i)*0.8)
		}
		s.choir(base, 4.06, ch[4], 0.032)
		if late {
			s.choir(base, 4.06, ch[5], 0.028)
		}

		root := ch[0] + 12
		for i, off := range bassPat {
			g := 0.074
			if i%4 == 0 {
				g = 0.105
			} else if off == 12 || off == 7 {
				g = 0.083
			}
			s.bass(base+float64(i)*0.25, root+off, 0.22, g, bassGrowl)
		}

		pool := [6]int{ch[1], ch[2], ch[3], ch[4], ch[4] + 12, ch[3] + 12}
		pat := p1a
		if late {
			if bar%2 == 0 {
				pat = p2a
			} else {
				pat = p2b
			}
		} else if bar%2 == 1 {
			pat = p1b
		}
		for step, idx := range pat {
			g := 0.080
			if step%4 == 0 {
				g = 0.100
			} else if step%2 == 1 {
				g = 0.064
			}
			s.pluck(base+float64(step)*0.25, pool[idx], 0.44, -0.3+0.12*float64(step%3), g, 0.82, 1.15, 0.25, 0.15)
		}

		if late {
			for step, idx := range stringPat {
				pan := 0.34
				if step%2 == 1 {
					pan = -0.34
				}
				s.stringsPulse(base+float64(step)*0.5, pool[idx], 0.44, pan, 0.052, 0.3)
			}
		}
		s.bossGroove(base, bar == 7 || bar == 15 || bar == 23)
	}

	s.riser(28, 4, 0.34)
	s.riser(60, 4, 0.34)
	s.riser(92, 4, 0.36)
	s.hit(drumGong, 0, 0.4, 0.12)
	s.hit(drumGong, 32, 0.38, -0.14)
	s.hit(drumGong, 64, 0.4, 0.08)

	for _, n := range bossEventsA() {
		s.lead(float64(n.bar*4)+n.beat, n.midi, n.dur, 0.135, 0.04, leadReed, 0.4, 0.18)
	}
	for _, n := range bossEventsB() {
		s.lead(float64(n.bar*4)+n.beat, n.midi, n.dur, 0.168, -0.04, leadBright, 0.4, 0.17)
	}
	for _, n := range bossEventsC() {
		beat := float64(n.bar*4) + n.beat
		s.lead(beat, n.midi, n.dur, 0.105, 0.16, leadReed, 0.4, 0.17)
		s.lead(beat, n.midi, n.dur, 0.115, -0.16, leadBright, 0.4, 0.17)
	}
}

func (s *score) bossGroove(base float64, fill bool) {
	s.hit(drumKick, base, 0.82, 0)
	s.hit(drumKick, base+2, 0.7, 0)
	s.hit(drumKick, base+2.75, 0.42, 0.05)
	s.hit(drumLow, base, 0.75, 0)
	s.hit(drumLow, base+1.5, 0.45, -0.12)
	s.hit(drumLow, base+2.5, 0.5, 0.1)
	s.hit(drumLow, base+3.25, 0.55, -0.08)
	s.hit(drumMid, base+0.75, 0.38, 0.18)
	s.hit(drumMid, base+1.0, 0.32, -0.18)
	s.hit(drumMid, base+2.25, 0.36, 0.12)
	s.hit(drumMid, base+3.0, 0.45, -0.12)
	s.hit(drumMid, base+3.75, 0.4, 0.16)
	s.hit(drumHigh, base+1.75, 0.26, -0.2)
	s.hit(drumHigh, base+3.5, 0.3, 0.22)
	s.hit(drumRim, base+0.5, 0.28, 0.24)
	s.hit(drumRim, base+1.25, 0.2, -0.24)
	s.hit(drumRim, base+2.5, 0.25, 0.2)
	s.hit(drumRim, base+3.5, 0.28, -0.2)
	for i := 0; i < 16; i++ {
		g := 0.075
		if i%4 == 0 {
			g = 0.145
		} else if i%2 == 0 {
			g = 0.105
		}
		pan := 0.22
		if i%2 == 1 {
			pan = -0.22
		}
		s.hit(drumShaker, base+float64(i)*0.25, g, pan)
	}
	if fill {
		kinds := [4]drumKind{drumHigh, drumMid, drumHigh, drumLow}
		for i, k := range kinds {
			s.hit(k, base+3.0+float64(i)*0.25, 0.38+0.09*float64(i), 0.12-0.08*float64(i))
		}
	}
}

func composeBossWar(s *score) {
	extra := []struct {
		beat float64
		kind drumKind
		gain float64
		pan  float64
	}{
		{0.25, drumMid, 0.42, -0.22}, {0.75, drumHigh, 0.36, 0.22},
		{1.25, drumMid, 0.44, -0.15}, {1.75, drumHigh, 0.38, 0.18},
		{2.25, drumMid, 0.44, -0.2}, {2.75, drumHigh, 0.38, 0.2},
		{3.25, drumMid, 0.46, -0.18}, {3.75, drumHigh, 0.4, 0.18},
	}
	for bar := 0; bar < bgmBossBars; bar++ {
		base := float64(bar * 4)
		for _, x := range extra {
			s.hit(x.kind, base+x.beat, x.gain, x.pan)
		}
		s.hit(drumKick, base+0.5, 0.42, 0)
		s.hit(drumKick, base+1.5, 0.5, 0)
		s.hit(drumKick, base+2.5, 0.42, 0)
		s.hit(drumKick, base+3.5, 0.5, 0.05)
		s.hit(drumLow, base+0.25, 0.36, 0.14)
		s.hit(drumLow, base+2.25, 0.36, -0.14)
		for i := 0; i < 16; i++ {
			g := 0.17
			if i%4 == 0 {
				g = 0.25
			} else if i%2 == 1 {
				g = 0.12
			}
			pan := 0.3
			if i%2 == 1 {
				pan = -0.3
			}
			s.hit(drumShaker, base+float64(i)*0.25, g, pan)
		}
		s.hit(drumRim, base+1.0, 0.26, -0.3)
		s.hit(drumRim, base+3.0, 0.26, 0.3)
		if bar == 7 || bar == 15 || bar == 23 {
			for i, k := range []drumKind{drumMid, drumHigh, drumMid, drumHigh} {
				s.hit(k, base+3.0+float64(i)*0.25, 0.5+0.08*float64(i), -0.12+0.08*float64(i))
			}
		}
		if bar == 0 || bar == 8 || bar == 16 {
			s.hit(drumKick, base, 0.7, 0)
			s.hit(drumLow, base, 0.5, 0)
		}
	}
}

// --- public builders -------------------------------------------------------

func stationLayout(st bgmStation) (bpm float64, bars int, seed uint64) {
	switch st {
	case bgmBattle:
		return bgmBattleBPM, bgmBattleBars, 0xb4771e
	case bgmBoss:
		return bgmBossBPM, bgmBossBars, 0xb055
	default:
		return bgmTitleBPM, bgmTitleBars, 0x7171e
	}
}

func buildBGMPCM(st bgmStation) []float32 {
	bpm, bars, seed := stationLayout(st)
	s := newScore(bpm, bars, seed)
	switch st {
	case bgmBattle:
		composeBattle(s)
	case bgmBoss:
		composeBoss(s)
	default:
		composeTitle(s)
	}
	return s.finish(0.135)
}

func buildBGM(st bgmStation) *audio.Sound {
	return audio.NewSound(bgmRate, 2, buildBGMPCM(st))
}

func buildBossWarDrums() *audio.Sound {
	s := newScore(bgmBossBPM, bgmBossBars, 0x77a2d5)
	composeBossWar(s)
	return audio.NewSound(bgmRate, 2, s.finish(0.12))
}
