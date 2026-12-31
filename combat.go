package main

import "math"

type slashDef struct {
	duration    float64
	activeStart float64
	activeEnd   float64
	damage      int
	reach       float64
	halfArc     float64
	knock       float64
	stun        float64
	interrupt   bool
	heavy       bool
	bypassGuard bool
}

var slashDefs = [...]slashDef{
	{duration: 0.30, activeStart: 0.05, activeEnd: 0.16, damage: 12, reach: 98, halfArc: math.Pi * 65 / 180, knock: 10, stun: 0.10},
	{duration: 0.30, activeStart: 0.05, activeEnd: 0.16, damage: 12, reach: 98, halfArc: math.Pi * 65 / 180, knock: 10, stun: 0.10},
	{duration: 0.46, activeStart: 0.08, activeEnd: 0.24, damage: 20, reach: 118, halfArc: math.Pi * 85 / 180, knock: 80, stun: 0.25, interrupt: true},
}

var greatswordSlashDefs = [...]slashDef{
	{duration: 0.48, activeStart: 0.10, activeEnd: 0.24, damage: 24, reach: 125, halfArc: math.Pi * 80 / 180, knock: 90, stun: 0.20, heavy: true},
	{duration: 0.64, activeStart: 0.14, activeEnd: 0.32, damage: 32, reach: 140, halfArc: math.Pi * 95 / 180, knock: 150, stun: 0.45, interrupt: true, heavy: true},
}

func (w *world) slashDefFor(step int) slashDef {
	if w.loadout.weapon == weaponGreatsword {
		return greatswordSlashDefs[step%len(greatswordSlashDefs)]
	}
	return slashDefs[step%len(slashDefs)]
}

func (w *world) scaledSlashDef(step int) slashDef {
	def := w.slashDefFor(step)
	if w.evolved() {
		switch {
		case w.loadout.weapon == weaponBlade && step == len(slashDefs)-1:
			def.halfArc = math.Pi
		case w.loadout.weapon == weaponGreatsword && step == len(greatswordSlashDefs)-1:
			def.reach += mountainReach
			def.bypassGuard = true
		}
	}
	s := w.stats()
	def.reach *= s.primaryRangeMul
	def.halfArc = math.Min(math.Pi, def.halfArc*(1+0.35*(s.primaryRangeMul-1)))
	cadence := s.primaryCadenceMul
	def.duration *= cadence
	def.activeStart *= cadence
	def.activeEnd *= cadence
	return def
}

func (w *world) currentSlashDef() slashDef {
	return w.scaledSlashDef(w.player.attackStep)
}

func (w *world) attackMoveFactor() float64 {
	return weaponDefFor(w.loadout.weapon).moveFactor
}

func weaponInterval(kind weaponKind) float64 { return weaponDefFor(kind).interval }

func autoAimRange(kind weaponKind) float64 { return weaponDefFor(kind).autoAim }

func weaponWindup(kind weaponKind) float64 { return weaponDefFor(kind).windup }

func (w *world) rollDamage(base, mul float64) int {
	s := w.stats()
	dmg := base * mul
	crit := false
	if s.critChance > 0 && w.combatRng.Float64() < s.critChance {
		dmg *= 1.5
		crit = true
	}
	// Purely for the damage-number style; the RNG draw above is unchanged.
	w.lastRollCrit = crit
	return max(1, int(math.Round(dmg)))
}

func (w *world) dashCooldown() float64 {
	return baseDashCooldown * w.stats().dashCDMul
}

func (w *world) burstRadius() float64 {
	return 210 * w.stats().ultSizeMul
}

func (w *world) burstDamage() int {
	return int(math.Round(42 * w.stats().ultDamageMul))
}

// sunArrowCutBudget is how many enemy bullets 贯日箭 can clear before it
// dissipates; it pierces enemies indefinitely (pierce=-1) and never refunds
// lantern energy.
const sunArrowCutBudget = 8

func (w *world) stepPlayer(in stepInput, dt float64) {
	p := &w.player
	s := w.stats()
	p.prev = p.pos

	p.invuln = max(0, p.invuln-dt)
	p.dashInvuln = max(0, p.dashInvuln-dt)
	p.hurtFlash = max(0, p.hurtFlash-dt)
	p.dashCooldown = max(0, p.dashCooldown-dt)
	w.mech.hasteTime = max(0, w.mech.hasteTime-dt)
	if p.comboTimer > 0 {
		p.comboTimer -= dt
		if p.comboTimer <= 0 {
			p.comboTimer = 0
			if p.attackTimer <= 0 {
				p.comboIndex = 0
			}
		}
	}

	move := in.move
	if l := move.len(); l > 1 {
		move = move.scale(1 / l)
	} else if l < 1e-9 {
		move = vec{}
	}
	// Moving does not override attack facing while attacking (e.g. backing
	// away from an enemy while firing toward it keeps aiming at the target).
	if move.len() > 0 && p.attackTimer <= 0 && !in.attackHeld {
		p.facing = move.norm()
	}

	if in.burstPressed {
		w.tryUltimate(in.attackDir)
		if w.state != stateBattle {
			return
		}
	}

	if in.dashPressed && p.dashTimer <= 0 && p.dashCooldown <= 0 {
		dir := move
		if dir.len() < 1e-9 {
			dir = p.facing
		}
		if dir.len() < 1e-9 {
			dir = vec{0, 1}
		}
		// Test the danger before the dash changes the keeper's position.
		willPerfectDodge := p.invuln <= 0 && w.qteThreatWithin(s.qteWindow)
		p.dashDir = dir.norm()
		p.dashTimer = dashDuration
		p.dashCooldown = w.dashCooldown()
		p.dashInvuln = s.qteWindow
		p.dashTrailTimer = 0
		p.dashSpent = false
		if s.resonances&tagMobility != 0 {
			w.mech.hasteTime = resHasteDuration
		}
		if w.loadout.hero == heroFeiyue {
			w.mech.feiyueEmpowerT = feiyueEmpowerDuration
		}
		w.cancelPlayerAttack(p)
		w.addTrail(p.pos, p.dashDir)
		w.addSparks(p.pos, p.dashDir.scale(-1), fxCyan, 5, 230, 0.65, 17)
		w.events = append(w.events, evDash)
		if willPerfectDodge {
			p.dashSpent = true
			w.triggerQTE()
		}
	}

	if p.dashTimer > 0 {
		step := dashDistance / dashDuration * dt
		p.pos = w.clampArenaP(p.pos.add(p.dashDir.scale(step)))
		p.dashTimer = max(0, p.dashTimer-dt)
		p.dashTrailTimer -= dt
		if p.dashTrailTimer <= 0 {
			w.addTrail(p.pos, p.dashDir)
			p.dashTrailTimer = 0.035
		}
		return
	}

	speed := playerSpeed * s.moveMul
	if w.mech.hasteTime > 0 {
		speed *= 1 + resHasteBonus
	}
	if p.attackTimer > 0 {
		speed *= w.attackMoveFactor()
	}
	p.pos = w.clampArenaP(p.pos.add(move.scale(speed * dt)))

	if p.attackTimer > 0 {
		p.attackElapsed += dt
		p.attackTimer -= dt
		if w.currentWeaponClass() == classSword {
			def := w.currentSlashDef()
			if p.attackElapsed-def.activeStart <= dt && p.attackElapsed >= def.activeStart {
				w.addArcGhost(p.pos, p.attackDir, p.attackStep)
			}
			if p.attackElapsed >= def.activeStart && p.attackElapsed <= def.activeEnd {
				w.resolveSlash()
			}
			if p.attackTimer <= 0 {
				p.attackTimer = 0
				p.attackElapsed = 0
				p.attackTotal = 0
				p.comboTimer = comboGrace
			}
		} else {
			if !p.attackFired && p.attackElapsed >= weaponWindup(w.loadout.weapon)*s.primaryCadenceMul {
				p.attackFired = true
				w.firePrimary(p.attackDir)
			}
			if p.attackTimer <= 0 {
				p.attackTimer = 0
				p.attackElapsed = 0
				p.attackTotal = 0
			}
		}
	} else if in.attackHeld {
		dir := in.attackDir
		if dir.len() < 1e-9 {
			dir = p.facing
		}
		w.startAttack(dir)
	}
}

func (w *world) startAttack(dir vec) {
	p := &w.player
	if dir = dir.norm(); dir.len() == 0 {
		dir = vec{1, 0}
	}
	p.attackDir = dir
	p.facing = dir
	p.attackElapsed = 0
	p.attackFired = false
	p.comboTimer = 0
	if w.currentWeaponClass() == classSword {
		// Snapshot dynamic melee buffs once per swing so multi-step active
		// windows apply one consistent multiplier to every target in arc.
		w.mech.swingMul, w.mech.swingForceCrit = w.consumePrimaryBuffs()
		w.mech.swingCuts = 0
		w.mech.swingWaveFired = false
		def := w.scaledSlashDef(p.comboIndex)
		p.attackStep = p.comboIndex
		count := len(slashDefs)
		if w.loadout.weapon == weaponGreatsword {
			count = len(greatswordSlashDefs)
		}
		p.comboIndex = (p.comboIndex + 1) % count
		p.attackTotal = def.duration
		p.attackTimer = def.duration
		if p.attackHitEnemies == nil {
			p.attackHitEnemies = make(map[int]struct{}, 8)
		} else {
			clear(p.attackHitEnemies)
		}
		if p.attackHitProjs == nil {
			p.attackHitProjs = make(map[int]struct{}, 8)
		} else {
			clear(p.attackHitProjs)
		}
		ev := evSlash1
		if w.loadout.weapon == weaponGreatsword {
			ev = evSlash3
		} else {
			switch p.attackStep {
			case 1:
				ev = evSlash2
			case 2:
				ev = evSlash3
			}
		}
		w.events = append(w.events, ev)
		return
	}
	p.attackStep = 0
	p.attackTotal = weaponInterval(w.loadout.weapon) * w.stats().primaryCadenceMul
	p.attackTimer = p.attackTotal
}

func (w *world) firePrimary(dir vec) {
	if dir = dir.norm(); dir.len() == 0 {
		dir = w.player.facing.norm()
	}
	if dir.len() == 0 {
		dir = vec{1, 0}
	}
	s := w.stats()
	p := &w.player
	scale := math.Sqrt(s.primaryRangeMul)
	origin := p.pos.add(dir.scale(playerRadius + 10))
	switch w.loadout.weapon {
	case weaponBow:
		shotMul, forceCrit := w.consumePrimaryBuffs()
		dmg, crit := w.rollPrimaryDamage(11, s.primaryDamageMul*shotMul, forceCrit)
		w.addPrimaryShot(projectile{
			pos: origin, vel: dir.scale(760), radius: 8 * scale,
			damage: dmg, crit: crit, primary: true,
			life: 0.82 * s.primaryRangeMul, shape: projArrow,
			knock: 10, stun: 0.05, gainEnergy: true,
			// Light homing: gentle curve within a shorter lock range so the
			// bow keeps its fast, direct feel and stays distinct from staff.
			homing: true, homingRange: 520, turnRate: 2.2,
		})
		w.addDirectedParticles(origin, dir, fxJade, 4, 150, 0.4, 2.2)
		w.events = append(w.events, evBow)
	case weaponCrossbow:
		shotMul, forceCrit := w.consumePrimaryBuffs()
		dmg, crit := w.rollPrimaryDamage(30, s.primaryDamageMul*shotMul, forceCrit)
		w.addPrimaryShot(projectile{
			pos: origin, vel: dir.scale(680), radius: 11 * scale,
			damage: dmg, crit: crit, primary: true,
			life: 1.0 * s.primaryRangeMul, shape: projBolt, pierce: 2,
			knock: 70, stun: 0.20, interrupt: true, gainEnergy: true,
		})
		w.addDirectedParticles(origin, dir, fxGold, 5, 170, 0.5, 3)
		w.addKick(dir.scale(-1), 1.2)
		w.events = append(w.events, evCrossbow)
	case weaponStaff:
		shotMul, forceCrit := w.consumePrimaryBuffs()
		dmg, crit := w.rollPrimaryDamage(18, s.primaryDamageMul*shotMul, forceCrit)
		w.addPrimaryShot(projectile{
			pos: origin, vel: dir.scale(360), radius: 18 * scale,
			damage: dmg, crit: crit, primary: true,
			life: 1.8 * s.primaryRangeMul, shape: projOrb,
			knock: 30, stun: 0.15, gainEnergy: true,
			homing: true, turnRate: 2.8,
			splashRadius: 50 * s.primaryRangeMul, splashFrac: 0.5,
		})
		w.addParticles(origin, fxViolet, 4, 110, 2.2)
		w.addSparks(origin, dir, fxGold, 3, 260, 0.6, 13)
		w.events = append(w.events, evCast)
	case weaponChakram:
		active := 0
		for i := range w.projectiles {
			if w.projectiles[i].friendly && w.projectiles[i].shape == projChakram {
				active++
			}
		}
		if active >= 2 {
			return
		}
		shotMul, forceCrit := w.consumePrimaryBuffs()
		dmg, crit := w.rollPrimaryDamage(12, s.primaryDamageMul*shotMul, forceCrit)
		w.addPrimaryShot(projectile{
			pos: origin, vel: dir.scale(520), radius: 24 * scale,
			damage: dmg, crit: crit, primary: true,
			life: 2.2, shape: projChakram, pierce: -1,
			knock: 20, stun: 0.08, gainEnergy: true,
			outTimer: 0.42 * s.primaryRangeMul,
		})
		w.addSparks(origin, dir, fxGold, 4, 280, 0.7, 16)
		w.events = append(w.events, evChakram)
	}
}

func (w *world) resolveSlash() {
	p := &w.player
	s := w.stats()
	def := w.currentSlashDef()
	reach := def.reach
	cosHalf := math.Cos(def.halfArc)
	swingMul := w.mech.swingMul
	if swingMul <= 0 {
		swingMul = 1
	}
	dmg, crit := w.rollPrimaryDamage(float64(def.damage), s.primaryDamageMul*swingMul, w.mech.swingForceCrit)
	pierceLv := w.levels[upPierceCrit]
	bypass := def.bypassGuard || (crit && pierceLv > 0)
	knock := def.knock
	stun := def.stun
	if w.loadout.weapon == weaponGreatsword && p.attackStep == 1 {
		knock *= 1.25
	}

	slashFX := hitFXBlade
	if w.loadout.weapon == weaponGreatsword {
		slashFX = hitFXGreatsword
	} else if p.attackStep == len(slashDefs)-1 {
		slashFX = hitFXBladeFinisher
	}
	hitAny := false
	for i := range w.enemies {
		e := &w.enemies[i]
		if e.hp <= 0 {
			continue
		}
		if _, ok := p.attackHitEnemies[e.id]; ok {
			continue
		}
		d := e.pos.sub(p.pos)
		dist := d.len()
		if dist > reach+e.radius {
			continue
		}
		if dist > 1e-9 && p.attackDir.dot(d.norm()) < cosHalf {
			continue
		}
		p.attackHitEnemies[e.id] = struct{}{}
		hitAny = true
		dir := aimAt(p.pos, e.pos, p.attackDir)
		tdmg := dmg
		if pierceLv > 0 && e.hp*2 > e.maxHP {
			tdmg = max(1, int(math.Round(float64(tdmg)*pierceCritHighHPMul(pierceLv))))
		}
		// Heavy swing sparks/impacts/kick are unified inside hitEnemyWithFeedback
		// via hitFXGreatsword so one blow never stacks duplicate bursts.
		w.hitEnemyWithFeedback(e, tdmg, dir, knock, stun, def.interrupt, true, hitFeedback{
			crit: crit, primary: true, bypassGuard: bypass, fxKind: slashFX,
		})
		if w.state != stateBattle {
			return
		}
	}

	n := 0
	for i := range w.projectiles {
		pr := w.projectiles[i]
		if pr.friendly {
			w.projectiles[n] = pr
			n++
			continue
		}
		d := pr.pos.sub(p.pos)
		dist := d.len()
		cut := false
		if dist <= reach+pr.radius {
			if _, done := p.attackHitProjs[pr.id]; !done && (dist <= 1e-9 || p.attackDir.dot(d.norm()) >= cosHalf) {
				p.attackHitProjs[pr.id] = struct{}{}
				cut = true
				hitAny = true
				w.gainEnergy(energyPerCut)
				if w.mech.swingCuts == 0 {
					w.refundDashOnCut()
				}
				w.recordBladeCut()
				w.mech.swingCuts++
				w.events = append(w.events, evCut)
				cutDir := d.norm()
				w.addDirectedParticles(pr.pos, cutDir, fxCyan, 4, 150, 0.9, 3)
				w.addSparks(pr.pos, cutDir, fxCyan, 4, 330, 0.8, 16)
				w.addImpactStyled(pr.pos, cutDir, 20, 0.16, false, fxCyan, impactCleave, 2)
			}
		}
		if !cut {
			w.projectiles[n] = pr
			n++
		}
	}
	clear(w.projectiles[n:])
	w.projectiles = w.projectiles[:n]

	// 剑澜 queues one sword wave into mech.pendingShots after w.projectiles has
	// been compacted (and queueing never touches w.projectiles anyway).
	if w.mech.swingCuts > 0 && !w.mech.swingWaveFired && w.levels[upCutWave] > 0 {
		w.mech.swingWaveFired = true
		w.queueCutWave(w.levels[upCutWave])
	}

	if hitAny {
		if def.heavy {
			w.beginHitstop(3)
			w.shake = max(w.shake, 8)
			w.events = append(w.events, evHeavyHit)
		} else {
			w.beginHitstop(1)
			w.shake = max(w.shake, 3)
		}
	}
}

func (w *world) tryUltimate(dir vec) {
	p := &w.player
	if p.energy < energyMax {
		return
	}
	if dir = dir.norm(); dir.len() == 0 {
		dir = p.facing.norm()
	}
	if dir.len() == 0 {
		dir = vec{0, -1}
	}
	p.energy = 0
	p.facing = dir
	s := w.stats()
	class := w.currentWeaponClass()

	// Tag every hit of this ultimate with a monotonically increasing serial so
	// 续焰 refunds energy at most once per enemy per cast within a fixed budget.
	w.ultCastSeq++
	if w.ultCastSeq <= 0 {
		w.ultCastSeq = 1
	}
	castID := w.ultCastSeq
	w.mech.ultRefundLeft = 0
	if ul := levelIndex4(w.levels[upUltSpark]); ul > 0 {
		w.mech.ultRefundLeft = ultRefundBudgetTable[ul]
	}

	switch class {
	case classSword:
		radius := 210 * s.ultSizeMul
		dmg := w.rollDamage(42, s.ultDamageMul)
		crit := w.lastRollCrit
		knock := 160.0
		if w.loadout.weapon == weaponGreatsword {
			knock = 230
		}
		hitAny := false
		for i := range w.enemies {
			e := &w.enemies[i]
			if e.hp <= 0 {
				continue
			}
			if e.pos.sub(p.pos).len() > radius+e.radius {
				continue
			}
			hitAny = true
			hitDir := aimAt(p.pos, e.pos, vec{1, 0})
			w.hitEnemyWithFeedback(e, dmg, hitDir, knock, 0.8, true, false, hitFeedback{
				crit: crit, ultCast: castID, fxKind: hitFXUltBurst,
			})
		}
		n := 0
		for i := range w.projectiles {
			pr := w.projectiles[i]
			if pr.friendly {
				w.projectiles[n] = pr
				n++
				continue
			}
			if pr.pos.sub(p.pos).len() <= radius+pr.radius {
				w.addParticles(pr.pos, fxCyan, 2, 90, 2.5)
				continue
			}
			w.projectiles[n] = pr
			n++
		}
		clear(w.projectiles[n:])
		w.projectiles = w.projectiles[:n]
		w.addPlayerWave(p.pos, radius, 0.38, fxGold, true, 3)
		w.addPlayerWave(p.pos, radius*0.62, 0.24, fxEmberCopper, true, 3)
		w.addBurstFXStyle(p.pos, radius, 0.58, fxGold, burstSword)
		w.addParticles(p.pos, fxGold, 22, 280, 4.5)
		w.addSparks(p.pos, vec{1, 0}, fxGold, 16, 690, math.Pi, 30)
		w.addEmbers(p.pos, fxCream, 12, 120, 3.6)
		w.addPopup(vec{p.pos.x, p.pos.y - 58}, ultimateName(w.loadout.weapon)+"！", popGold)
		p.invuln = max(p.invuln, burstInvuln)
		w.shake = max(w.shake, 18)
		w.beginHitstop(4)
		w.events = append(w.events, evBurst)
		if hitAny {
			w.events = append(w.events, evHeavyHit)
		}
	case classBow:
		radius := 34.0
		knock := 150.0
		if w.loadout.weapon == weaponCrossbow {
			radius = 46
			knock = 190
		}
		origin := p.pos.add(dir.scale(playerRadius + 16))
		dmg := w.rollDamage(58, s.ultDamageMul)
		crit := w.lastRollCrit
		w.addFriendlyProjectile(projectile{
			pos: origin, vel: dir.scale(930), radius: radius * s.ultSizeMul,
			damage: dmg, crit: crit, ultCast: castID,
			life: 1.15, shape: projSunArrow, pierce: -1, cutBudget: sunArrowCutBudget,
			knock: knock, stun: 0.5, interrupt: true,
		})
		w.addPlayerWave(p.pos, 95*s.ultSizeMul, 0.25, fxGold, true, 3)
		w.addParticles(origin, fxGold, 14, 220, 3.6)
		w.addPopup(vec{p.pos.x, p.pos.y - 58}, "贯日！", popGold)
		p.invuln = max(p.invuln, 0.35)
		w.shake = max(w.shake, 14)
		w.beginHitstop(4)
		w.events = append(w.events, evBurst)
	case classCaster:
		dmg := w.rollDamage(22, s.ultDamageMul)
		crit := w.lastRollCrit
		base := math.Atan2(dir.y, dir.x)
		count := 8
		for i := range count {
			ang := base + float64(i)*2*math.Pi/float64(count)
			v := vec{math.Cos(ang), math.Sin(ang)}
			origin := p.pos.add(v.scale(playerRadius + 12))
			w.addFriendlyProjectile(projectile{
				pos: origin, vel: v.scale(340), radius: 14 * s.ultSizeMul,
				damage: dmg, crit: crit, ultCast: castID, life: 1.25 * math.Sqrt(s.ultSizeMul), shape: projStar,
				pierce: -1, knock: 90, stun: 0.20, interrupt: false,
			})
		}
		w.addPlayerWave(p.pos, 150*s.ultSizeMul, 0.35, fxViolet, true, 3)
		w.addBurstFXStyle(p.pos, 170*s.ultSizeMul, 0.50, fxViolet, burstStarRing)
		w.addParticles(p.pos, fxViolet, 14, 250, 4.0)
		w.addSparks(p.pos, vec{1, 0}, fxGold, 12, 580, math.Pi, 24)
		w.addEmbers(p.pos, fxViolet, 6, 120, 3.0)
		w.addPopup(vec{p.pos.x, p.pos.y - 58}, "星环！", popViolet)
		p.invuln = max(p.invuln, 0.35)
		w.shake = max(w.shake, 12)
		w.beginHitstop(3)
		w.events = append(w.events, evBurst)
	}
	if s.resonances&tagUlt != 0 {
		w.healInBattle(resUltHeal)
	}
	// 温灯 leaves a burning lantern field on a successful ultimate cast.
	if lv := levelIndex4(w.levels[upEmberField]); lv > 0 {
		w.addEmberField(p.pos, emberFieldBaseRadius*s.ultSizeMul, lv)
	}
	w.cancelPlayerAttack(p)
}
