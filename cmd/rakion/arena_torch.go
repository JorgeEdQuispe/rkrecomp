package main

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
	"rakion/internal/rkassets"
)

type torchSprite struct {
	strip   rl.Texture2D
	seconds float64
}

type arenaTorches struct {
	sites   []rkassets.WorldTorch
	sprites map[string]torchSprite
	field   rl.Texture2D
	grid    rl.Vector4 // XZ origin, columns, rows
	cell    float32
	ice     bool
}

func (t *arenaTorches) load(pack *rkassets.XFS2, sites []rkassets.WorldTorch, ice []iceEmitter, solid, passable, decor []rkassets.CostumePart) error {
	if len(sites)+len(ice) == 0 {
		return nil
	}
	t.sprites = make(map[string]torchSprite)
	for _, s := range sites {
		if _, ok := t.sprites[s.Texture]; ok {
			continue
		}
		data, err := pack.ReadFile(s.Texture)
		if err != nil {
			return err
		}
		im, frames, err := rkassets.ReadRGBAFrameStrip(data)
		if err != nil {
			return err
		}
		seconds, ok := rkassets.TorchFrameSeconds(data, frames)
		if !ok || im.Rect.Dy() != frames*im.Rect.Dx() {
			return fmt.Errorf("animación de antorcha inválida: %s", s.Texture)
		}
		// Additive blending multiplies the painted flame by its alpha.
		// Give the luminous core headroom against the newly lit holder.
		for i := 0; i < len(im.Pix); i += 4 {
			im.Pix[i] = byte(min(255, int(im.Pix[i])*3/2))
			im.Pix[i+1] = byte(min(255, int(im.Pix[i+1])*7/5))
			im.Pix[i+2] = byte(min(255, int(im.Pix[i+2])*5/4))
			im.Pix[i+3] = byte(min(255, int(im.Pix[i+3])*3/2))
		}
		tex := menuTexture(im)
		if tex.ID == 0 {
			return fmt.Errorf("textura de antorcha no disponible: %s", s.Texture)
		}
		t.sprites[s.Texture] = torchSprite{tex, seconds}
	}
	t.sites = sites
	t.ice = len(ice) > 0
	t.bake(ice, opaqueArenaTriangles(solid, passable), opaqueArenaTriangles(decor))
	return nil
}

func (t *arenaTorches) close() {
	for _, s := range t.sprites {
		rl.UnloadTexture(s.strip)
	}
	if t.field.ID != 0 {
		rl.UnloadTexture(t.field)
	}
}

func (t *arenaTorches) draw(camera rl.Camera3D, seconds float64) {
	if len(t.sites) == 0 {
		return
	}
	rl.BeginBlendMode(rl.BlendAdditive)
	rl.DisableDepthMask()
	for i, s := range t.sites {
		sprite := t.sprites[s.Texture]
		drawFireFrame(camera, sprite.strip, worldPoint(s.Center), rl.NewVector2(s.Width, s.Height), int(seconds/sprite.seconds)+7*i, rl.White)
	}
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

const torchDepthSide = 32
const torchDataWidth = 256
const torchUnit int32 = 10

func octRay(x, y int) rl.Vector3 {
	u, v := (float32(x)+.5)*2/torchDepthSide-1, (float32(y)+.5)*2/torchDepthSide-1
	z := 1 - abs32(u) - abs32(v)
	if z < 0 {
		u, v = float32(math.Copysign(float64(1-abs32(v)), float64(u))), float32(math.Copysign(float64(1-abs32(u)), float64(v)))
	}
	return rl.Vector3Normalize(rl.NewVector3(u, v, z))
}

func torchTree(tris [][3]rl.Vector3) *collisionTree {
	faces := make([]collisionFace, 0, len(tris))
	for _, tri := range tris {
		faces = appendFace(faces, tri[0], tri[1], tri[2])
	}
	return buildCollisionTree(faces)
}

// Return the hit plane relative to the emitter, even when tracing from
// just past the cup for the reflected light.
func torchBlocker(tree *collisionTree, p, dir rl.Vector3, start, end float32) ([4]float32, float32) {
	var hit rl.RayCollision
	if tree != nil && end > start {
		d, order := end-start, 0
		tree.trace(rl.NewRay(rl.Vector3Add(p, rl.Vector3Scale(dir, start)), dir), &d, &order, &hit)
		if hit.Hit {
			n := hit.Normal
			return [4]float32{n.X, n.Y, n.Z, (start + d) * rl.Vector3DotProduct(n, dir)}, start + d
		}
	}
	return [4]float32{}, end
}

// The cup casts a full direct shadow. A little diffuse light wraps around
// it; the room geometry and props beyond the fixture still block that light.
func (t *arenaTorches) bake(ice []iceEmitter, room, props [][3]rl.Vector3) {
	walls, decor := torchTree(room), torchTree(props)
	type emitter struct {
		position       rl.Vector3
		reach, fixture float32
		ice            *iceEmitter
	}
	var sources []emitter
	for _, s := range t.sites {
		p := worldPoint(s.Center)
		p.Y -= s.Height * .12 // the hot core lies below the middle of the sprite
		sources = append(sources, emitter{p, min(11, max(3, s.Height*3.8)), min(2, s.Height*.78), nil})
	}
	for i := range ice {
		s := &ice[i]
		sources = append(sources, emitter{rl.Vector3Add(s.center, s.inward), 25, 0, s})
	}
	lo, hi := sources[0].position, sources[0].position
	var maxReach float32
	for _, s := range sources {
		lo, hi = rl.Vector3Min(lo, s.position), rl.Vector3Max(hi, s.position)
		maxReach = max(maxReach, s.reach)
	}
	t.cell = max(4, (hi.X-lo.X+2*maxReach)/128, (hi.Z-lo.Z+2*maxReach)/128)
	nx, nz := 1+int((hi.X-lo.X+2*maxReach)/t.cell), 1+int((hi.Z-lo.Z+2*maxReach)/t.cell)
	t.grid = rl.NewVector4(lo.X-maxReach, lo.Z-maxReach, float32(nx), float32(nz))
	cells := make([][]int, nx*nz)
	data := make([][4]float32, len(cells))
	var rays [torchDepthSide * torchDepthSide]rl.Vector3
	for i := range rays {
		rays[i] = octRay(i%torchDepthSide, i/torchDepthSide)
	}
	for _, s := range sources {
		p, reach, fixture := s.position, s.reach, s.fixture
		source := len(data)
		data = append(data, [4]float32{p.X, p.Y, p.Z, reach})
		if ice := s.ice; ice != nil {
			// The ice surface and shadow origin are separate. A narrow
			// seam stores its half-edge; a broad face stores area and normal.
			data[source][3] = -reach
			axis := ice.half
			if ice.area > 0 {
				axis = rl.Vector3Normalize(ice.inward)
			}
			data = append(data, [4]float32{ice.center.X, ice.center.Y, ice.center.Z, ice.area}, [4]float32{axis.X, axis.Y, axis.Z})
		}
		var planes [2 * torchDepthSide * torchDepthSide][4]float32
		for i, dir := range rays {
			wall, wallDist := torchBlocker(walls, p, dir, 0, reach)
			prop, propDist := torchBlocker(decor, p, dir, 0, wallDist)
			direct, bounce := wall, wall
			if propDist < wallDist {
				direct, bounce = prop, prop
				if dir.Y < 0 && propDist < fixture {
					bounce = wall
					if next, dist := torchBlocker(decor, p, dir, fixture, wallDist); dist < wallDist {
						bounce = next
					}
				}
			}
			if s.ice != nil {
				planes[i] = direct
				continue
			}
			planes[2*i], planes[2*i+1] = direct, bounce
		}
		if s.ice != nil {
			data = append(data, planes[:len(rays)]...)
		} else {
			data = append(data, planes[:]...)
		}
		for z := max(0, int((p.Z-reach-t.grid.Y)/t.cell)); z <= min(nz-1, int((p.Z+reach-t.grid.Y)/t.cell)); z++ {
			for x := max(0, int((p.X-reach-t.grid.X)/t.cell)); x <= min(nx-1, int((p.X+reach-t.grid.X)/t.cell)); x++ {
				idx := z*nx + x
				cells[idx] = append(cells[idx], source)
			}
		}
	}
	for i, list := range cells {
		data[i] = [4]float32{float32(len(data)), float32(len(list))}
		for _, src := range list {
			data = append(data, [4]float32{float32(src)})
		}
	}
	height := (len(data) + torchDataWidth - 1) / torchDataWidth
	data = append(data, make([][4]float32, height*torchDataWidth-len(data))...)
	raw := unsafe.Slice((*byte)(unsafe.Pointer(unsafe.SliceData(data))), len(data)*16)
	t.field = rl.LoadTextureFromImage(rl.NewImage(raw, torchDataWidth, int32(height), 1, rl.UncompressedR32g32b32a32))
	runtime.KeepAlive(data)
}

func (l *sceneLights) useTorches(level *geometry) {
	var grid rl.Vector4
	var clock [2]float32
	var ice float32
	if level != nil {
		clock[1] = float32(level.scenerySeconds)
		if level.torches.ice {
			ice = 1
		}
	}
	if level != nil && level.torches.field.ID != 0 {
		t := &level.torches
		grid = t.grid
		rl.ActiveTextureSlot(torchUnit)
		rl.EnableTexture(t.field.ID)
		rl.ActiveTextureSlot(0)
		clock[0] = 1 / t.cell
	}
	l.scalar(l.cavernIce, ice)
	l.uniform(l.sceneryClock, clock[:], rl.ShaderUniformVec2)
	l.uniform(l.torchGrid, []float32{grid.X, grid.Y, grid.Z, grid.W}, rl.ShaderUniformVec4)
}

const torchShader = `
uniform sampler2D torchField;
uniform vec4 torchGrid;
uniform float cavernIce;
vec4 torchData(int index) {return texelFetch(torchField,ivec2(index%256,index/256),0);}
float torchPlaneVisibility(vec4 plane,vec3 ray,float distance) {
    float denom=dot(plane.xyz,ray);
    float h=abs(denom)>.0001 ? plane.w/denom : -1.0;
    return h<=0.0 ? 1.0 : 1.0-smoothstep(.04,.14,distance-h);
}
vec2 torchVisibility(vec3 ray,float distance,int planes,int stride) {
    vec3 oct=ray/max(.00001,dot(abs(ray),vec3(1)));
    vec2 uv=oct.z>=0.0 ? oct.xy : (1.0-abs(oct.yx))*mix(vec2(-1),vec2(1),greaterThanEqual(oct.xy,vec2(0)));
    vec2 at=(uv*.5+.5)*32.0-.5, f=fract(at);
    vec2 visible=vec2(0.0);
    for(int j=0;j<4;j++) {
        ivec2 corner=ivec2(j%2,j/2);
        ivec2 tap=clamp(ivec2(floor(at))+corner,ivec2(0),ivec2(31));
        int k=tap.y*32+tap.x;
        // Intersect the stored blocker plane with this fragment's ray.
        // Comparing neighbour distances directly stripes grazing walls.
        int tapIndex=planes+stride*k;
        float direct=torchPlaneVisibility(torchData(tapIndex),ray,distance);
        float bounce=direct;
        if(stride==2 && ray.y<0.0 && direct<1.0)
            bounce=torchPlaneVisibility(torchData(tapIndex+1),ray,distance);
        vec2 w=mix(1.0-f,f,vec2(corner));
        visible+=w.x*w.y*vec2(direct,bounce);
    }
    return visible;
}
float torchLighting(vec3 n,vec3 face,vec3 v,float power,inout vec3 light,inout vec3 spec) {
    if(torchGrid.z<=0.0) return 0.0;
    ivec2 cell=ivec2(floor((world.xz-torchGrid.xy)*sceneryClock.x));
    if(any(lessThan(cell,ivec2(0))) || any(greaterThanEqual(cell,ivec2(torchGrid.zw)))) return 0.0;
    vec2 list=torchData(cell.y*int(torchGrid.z)+cell.x).xy;
    float seamGlow=0.0;
    for(int i=0;i<int(list.y);i++) {
        int source=int(torchData(int(list.x)+i).x);
        vec4 emitter=torchData(source);
        vec3 delta=emitter.xyz-world;
        float d2=dot(delta,delta);
        if(d2>=emitter.w*emitter.w) continue;
        vec3 dir=delta*inversesqrt(max(d2,.0001));
        vec3 ray=world+.06*face-emitter.xyz;
        float distance=max(length(ray),.001);
#if !defined(TERRAIN) && !defined(CREATURE)
        if(emitter.w<0.0) {
            vec4 surface=torchData(source+1);
            vec3 center=surface.xyz, halfEdge=torchData(source+2).xyz;
            float outgoing=dot(halfEdge,-dir);
            if(surface.w>0.0 && outgoing<=0.0) continue;
            vec2 seen=torchVisibility(ray/distance,distance,source+3,1);
            if(seen.x<=0.0) continue;
            float fade=1.0-smoothstep(.4,1.0,d2/(emitter.w*emitter.w));
            if(surface.w>0.0) {
                // Projected solid angle of an emitting patch. Broad faces
                // throw light sideways; the underside lights the pool.
                float omega=surface.w*outgoing/(d2+.32*surface.w);
                vec3 incident=vec3(.60,1.40,2.05)*omega*fade*seen.x;
                float cosine=max(0.0,dot(n,dir));
                light+=incident*(.09+.91*cosine);
                spec+=incident*cosine*pow(max(0.0,dot(n,normalize(dir+v))),max(4.0,power/(1.0+3.0*omega)));
                continue;
            }
            float extent=length(halfEdge);
            vec3 axis=halfEdge/extent;
            vec3 offset=world-center;
            float along=dot(offset,axis);
            vec3 closest=center+axis*clamp(along,-extent,extent);
            float width=length(world-closest);
            seamGlow=max(seamGlow,seen.x*exp(-2.8*width));
            // Integrate a softened line, rather than painting a row of
            // point-light circles below a long fissure.
            vec3 perpendicular=delta-axis*dot(delta,axis);
            float radial2=13.0+dot(perpendicular,perpendicular);
            vec2 ends=dot(delta,axis)+vec2(-extent,extent);
            vec2 weights=ends*inversesqrt(radial2+ends*ends);
            float energy=(weights.y-weights.x)/radial2;
            energy*=seen.x*fade;
            vec3 incident=energy*vec3(4.8,10.5,15.2);
            vec3 toLine=delta-axis*clamp(dot(delta,axis),-extent,extent);
            vec3 lineDir=toLine*inversesqrt(max(.0001,dot(toLine,toLine)));
            float cosine=max(0.0,dot(n,lineDir));
            light+=incident*(.32+.68*cosine);
            spec+=incident*cosine*pow(max(0.0,dot(n,normalize(lineDir+v))),power*.55);
            continue;
        }
#endif
        vec2 seen=torchVisibility(ray/distance,distance,source+1,2);
        float flicker=1.0+.065*sin(sceneryClock.y*8.0+float(source))+.035*sin(sceneryClock.y*13.7+emitter.z);
        vec3 fire=vec3(4.15,1.55,.36)*flicker*(1.0-smoothstep(.12,1.0,d2/(emitter.w*emitter.w)))/(1.0+.50*d2);
        float cosine=max(dot(n,dir),0.0);
        float below=smoothstep(.05,.80,dir.y);
        light+=fire*(seen.x*(.12+.88*cosine)+seen.y*below*(.40+.28*cosine));
        spec+=.32*fire*seen.x*cosine*pow(max(0.0,dot(n,normalize(dir+v))),power);
    }
    return seamGlow;
}`
