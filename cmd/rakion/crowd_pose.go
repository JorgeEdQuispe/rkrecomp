package main

import (
	"slices"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The medium-distance poses use a finite set of times. Keep immutable
// positions and normals for each one the camera actually sees. Texture
// coordinates, indices, materials and textures still belong to the skin.
const crowdPoseBudget = 64 << 20

type bakedPose struct {
	model  rl.Model
	meshes []rl.Mesh
	buffer uint32
}

type poseVertex struct {
	point, normal [3]float32
}

func (p *bakedPose) close() {
	for _, m := range p.meshes {
		rl.UnloadVertexArray(m.VaoID)
	}
	if p.buffer != 0 {
		rl.UnloadVertexBuffer(p.buffer)
	}
	*p = bakedPose{}
}

func (b *arenaCrowd) poseModel(batch poseBatch, skin *creatureSkin) rl.Model {
	a := skin.motion
	a.play.Select(batch.clip)
	a.time = batch.time
	p := batch.baked
	if p.buffer != 0 || b.bakePose(p, a, skin.model) {
		return p.model
	}
	// Systems that cannot allocate a separate VAO keep the immediate
	// drawing path, as do additional poses once the cache is full.
	a.sample(skin.model)
	return reliefDrawView(skin.model, true)
}

func (b *arenaCrowd) bakePose(p *bakedPose, a *actorMotion, m rl.Model) bool {
	l := reliefLODs[m.Meshes]
	if l == nil || len(l.order) == 0 {
		return false
	}
	const stride = int(unsafe.Sizeof(poseVertex{}))
	n := len(l.order)
	if b.poseBytes+n*stride > crowdPoseBudget {
		return false
	}
	var size int
	for _, v := range l.meshes {
		if v.VaoID == 0 || v.VboID == nil {
			return false
		}
		size += int(v.VertexCount)
	}
	if size != n {
		return false
	}

	a.play.Sample(a.time)
	b.staging = slices.Grow(b.staging[:0], n)[:n]
	for j, i := range l.order {
		b.staging[j] = poseVertex{a.play.Positions[i], a.play.Normals[i]}
	}
	p.buffer = rl.LoadVertexBuffer(b.staging, false)
	if p.buffer == 0 {
		return false
	}
	p.meshes = make([]rl.Mesh, 0, len(l.meshes))
	base := int32(0)
	for _, mesh := range l.meshes {
		mesh.VaoID = rl.LoadVertexArray()
		if mesh.VaoID == 0 || !rl.EnableVertexArray(mesh.VaoID) {
			if mesh.VaoID != 0 {
				rl.UnloadVertexArray(mesh.VaoID)
			}
			p.close()
			return false
		}
		rl.EnableVertexBuffer(p.buffer)
		rl.SetVertexAttribute(0, 3, rl.Float, false, int32(stride), base)
		rl.SetVertexAttribute(2, 3, rl.Float, false, int32(stride), base+12)
		rl.EnableVertexAttribute(0)
		rl.EnableVertexAttribute(2)
		base += mesh.VertexCount * int32(stride)
		// attachReliefLOD creates only UV0 (slot 1) and an optional
		// element buffer (slot 6), besides the two animated attributes.
		buffers := unsafe.Slice(mesh.VboID, 7)
		rl.EnableVertexBuffer(buffers[1])
		rl.SetVertexAttribute(1, 2, rl.Float, false, 0, 0)
		rl.EnableVertexAttribute(1)
		if mesh.Indices != nil {
			rl.EnableVertexBufferElement(buffers[6])
		}
		rl.DisableVertexArray()
		rl.DisableVertexBuffer()
		p.meshes = append(p.meshes, mesh)
	}
	m.Meshes = unsafe.SliceData(p.meshes)
	m.MeshMaterial = unsafe.SliceData(l.materials)
	m.MeshCount = int32(len(p.meshes))
	p.model = m
	b.poseBytes += stride * n
	return true
}
