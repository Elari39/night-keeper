package main

import "github.com/egoist/mygo/audio"

// Cross-frame SFX voice management (fixed arrays, zero per-frame heap alloc):
// per-event concurrent caps, total pool cap with strict priority preemption,
// immediate silence on mute and per-tick pruning of finished players.

const maxActiveVoices = 24

type activeVoice struct {
	p        *audio.Player
	ev       soundEvent
	priority int
}

// stopAllVoices stops and clears all tracked SFX players (used on mute so
// 1.8–2.3s long melodies and ringing hits cut immediately instead of ringing on).
func (s *sounds) stopAllVoices() {
	for i := 0; i < s.activeN; i++ {
		if s.active[i].p != nil {
			s.active[i].p.Stop()
		}
		s.active[i] = activeVoice{}
	}
	s.activeN = 0
}

// pruneVoices compacts the fixed active array in place, dropping players that
// have finished naturally. Zero heap allocations.
func (s *sounds) pruneVoices() {
	n := 0
	for i := 0; i < s.activeN; i++ {
		av := s.active[i]
		if av.p != nil && av.p.Playing() {
			s.active[n] = av
			n++
		}
	}
	for i := n; i < s.activeN; i++ {
		s.active[i] = activeVoice{}
	}
	s.activeN = n
}

func voicePriority(ev soundEvent) int {
	switch ev {
	case evWarnCharge, evWarnBlast, evHurt, evQte, evBurst, evReady, evBossPhase:
		return 4 // critical survival/dodge/ultimate cues
	case evKill, evHeavyHit, evStageClear, evVictory, evDefeat, evChoose:
		return 3
	case evDash, evSlash1, evSlash2, evSlash3, evCut, evBow, evCrossbow, evCast, evChakram, evCrit:
		return 2
	default:
		return 1 // ordinary hit / slow shimmer / menu
	}
}

// voiceEventCap is the max concurrent players of the SAME event type across
// frames (distinct from the single-batch dedupe array).
func voiceEventCap(ev soundEvent) int {
	switch ev {
	case evHit:
		return 4
	case evCrit:
		return 3
	case evCut, evCrossbow, evChakram, evWarnCharge:
		return 3
	case evBow, evCast, evSlash1, evSlash2, evSlash3, evKill:
		return 4
	case evWarnBlast:
		return 3
	}
	return 3
}

func (s *sounds) countActiveEvent(ev soundEvent) int {
	n := 0
	for i := 0; i < s.activeN; i++ {
		if s.active[i].ev == ev {
			n++
		}
	}
	return n
}

// evictLowestFor makes room in a full voice pool by stopping the oldest
// lowest-priority voice ONLY if newPriority is strictly higher.
func (s *sounds) evictLowestFor(newPriority int) bool {
	if s.activeN < maxActiveVoices {
		return true
	}
	lowestIdx, lowestP := 0, s.active[0].priority
	for i := 1; i < s.activeN; i++ {
		if s.active[i].priority < lowestP {
			lowestP = s.active[i].priority
			lowestIdx = i
		}
	}
	if newPriority <= lowestP {
		return false
	}
	if s.active[lowestIdx].p != nil {
		s.active[lowestIdx].p.Stop()
	}
	copy(s.active[lowestIdx:], s.active[lowestIdx+1:s.activeN])
	s.active[s.activeN-1] = activeVoice{}
	s.activeN--
	return true
}
