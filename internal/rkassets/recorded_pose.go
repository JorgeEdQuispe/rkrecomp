package rkassets

// RecordedPose keeps the joint transforms for one frame, including
// accessory rigs. It belongs to a specific loaded model and is reusable.
type RecordedPose struct {
	rig     *Playback
	clip    int
	bones   []bindMatrix
	support legSupport
}

func (p *RecordedPose) Capture(v *Playback) {
	if v == nil {
		*p = RecordedPose{}
		return
	}
	n := len(v.bones)
	if v.hasFlex {
		for i := range v.parts {
			if f := v.parts[i].flex; f != nil {
				n += len(f.bones)
			}
		}
	}
	if cap(p.bones) < n {
		p.bones = make([]bindMatrix, n)
	}
	p.rig, p.clip, p.bones = v, v.current, p.bones[:n]
	at := 0
	copyFrom := func(bones []poseBone) {
		for i := range bones {
			p.bones[at] = bones[i].global
			at++
		}
	}
	copyFrom(v.bones)
	p.support = append(p.support[:0], v.gait.support...)
	if v.hasFlex {
		for i := range v.parts {
			if f := v.parts[i].flex; f != nil {
				copyFrom(f.bones)
			}
		}
	}
}

// Restore moves the mesh to the captured pose without playing another
// clip, advancing a gait or stepping a flexible joint. The caller saves
// the current pose before reviewing and restores it when leaving.
func (p *RecordedPose) Restore(v *Playback) bool {
	if v == nil || v != p.rig {
		return false
	}
	at := 0
	apply := func(bones []poseBone) {
		for i := range bones {
			b := &bones[i]
			b.global = p.bones[at]
			b.delta = b.global.child(b.inverse)
			at++
		}
	}
	v.current = p.clip
	apply(v.bones)
	v.gait.support = append(v.gait.support[:0], p.support...)
	if v.hasFlex {
		for i := range v.parts {
			if f := v.parts[i].flex; f != nil {
				apply(f.bones)
			}
		}
	}
	v.skinPose()
	return true
}
