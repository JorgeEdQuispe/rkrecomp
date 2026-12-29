package main

import (
	"image"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// WLD UVs repeat. Trace with neighbouring tiles around the review grid so
// contours, highlight detection and bevels continue across all four edges.
func arenaHeightMap(src *image.NRGBA) *image.NRGBA {
	size := reviewSize(src.Bounds())
	tile := reliefPaint(src, size)
	const pad = 8
	padded := image.NewNRGBA(image.Rect(0, 0, size.X+2*pad, size.Y+2*pad))
	mask := image.NewGray(padded.Rect)
	for y := 0; y < padded.Rect.Dy(); y++ {
		for x := 0; x < padded.Rect.Dx(); x++ {
			u := ((x-pad)%size.X + size.X) % size.X
			v := ((y-pad)%size.Y + size.Y) % size.Y
			padded.SetNRGBA(x, y, tile.NRGBAAt(u, v))
			mask.Pix[y*mask.Stride+x] = 255
		}
	}
	base := baseRelief(padded, mask)
	// Keep broad stones above the dark mortar even when a low-resolution
	// preview has filtered away their thin contour. Work relative to nearby
	// paint so a baked light gradient doesn't turn a wall into a ramp.
	luma := sampleAtlas(padded, padded.Rect.Size())
	for y := pad - 1; y <= pad+size.Y; y++ {
		for x := pad - 1; x <= pad+size.X; x++ {
			k := y*luma.Stride + x
			around := (int(luma.Pix[k-6]) + int(luma.Pix[k+6]) + int(luma.Pix[k-6*luma.Stride]) + int(luma.Pix[k+6*luma.Stride])) / 4
			base.Pix[k] = byte(max(0, min(126, int(base.Pix[k])+24+int(luma.Pix[k])-around)))
		}
	}
	contours := liveVectorLayer(padded, mask)
	field := image.NewGray(image.Rectangle{Max: size.Mul(2)})
	for y := 0; y < field.Rect.Dy(); y++ {
		for x := 0; x < field.Rect.Dx(); x++ {
			u, v := x+2*pad, y+2*pad
			h := 2 * sampleGray(base, (float64(u)+.5)/2, (float64(v)+.5)/2)
			if contours != nil {
				h += .85 * float64(contours.RGBAAt(u, v).R)
			}
			field.Pix[y*field.Stride+x] = byte(min(255, h))
		}
	}
	// Soften the inferred bevel before taking slopes: low-resolution paint
	// often has mottling inside a stone block that isn't a second carved edge.
	w, h := field.Rect.Dx(), field.Rect.Dy()
	at := func(x, y int) int {
		return int(field.GrayAt((x%w+w)%w, (y%h+h)%h).Y)
	}
	bevel := image.NewGray(field.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			cross := at(x-2, y) + at(x+2, y) + at(x, y-2) + at(x, y+2)
			diagonal := at(x-2, y-2) + at(x+2, y-2) + at(x-2, y+2) + at(x+2, y+2)
			bevel.Pix[y*w+x] = byte((4*at(x, y) + 2*cross + diagonal + 8) / 16)
		}
	}
	field = bevel
	// Pack height, signed slopes and a short-range ambient cavity term.
	result := image.NewNRGBA(field.Rect)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			height := at(x, y)
			dx, dy := at(x+1, y)-at(x-1, y), at(x, y+1)-at(x, y-1)
			around := (at(x-3, y) + at(x+3, y) + at(x, y-3) + at(x, y+3)) / 4
			cavity := min(140, 2*max(0, around-height))
			result.SetNRGBA(x, y, color.NRGBA{byte(height), byte(128 + dx/2), byte(128 + dy/2), byte(255 - cavity)})
		}
	}
	return result
}

func arenaHeightTexture(paint *image.NRGBA) rl.Texture2D {
	tex := menuTexture(arenaHeightMap(paint))
	if tex.ID != 0 {
		rl.SetTextureWrap(tex, rl.WrapRepeat)
		trilinear.apply(&tex, "")
	}
	return tex
}

const grainSeedGLSL = `float grainSeed(vec2 cell) {
    vec3 p = fract(cell.xyx * vec3(.1031,.11369,.13787));
    p += dot(p,p.yzx+19.19);
    return fract((p.x+p.y)*p.z);
}
`

const arenaReliefShader = `
uniform float arenaReliefMode;
float arenaReliefStrength() {
    if (arenaReliefMode < .5) return 0.0;
    return arenaReliefMode > 1.5 ? .92 : .38;
}
// Tile depth, fine grain, specular strength and exponent, in the same order
// as the ten physical entries in arenaMaterialNames.
const vec4 arenaFinishResponse[10] = vec4[10](
    vec4(.030,.19,.10,18), vec4(.050,.32,.065,9), vec4(.030,.12,.18,26),
    vec4(.032,.05,.90,64), vec4(.035,.07,.80,90), vec4(.038,.23,.18,12),
    vec4(.055,.36,.045,8), vec4(.018,.18,.04,8), vec4(.025,.12,.23,27),
    vec4(.018,.08,.14,20)
);

` + grainSeedGLSL + `
#if defined(TERRAIN) && !defined(CEILING_ROOM)
uniform sampler2D grainTile;
#endif
// Analytic gradient of periodic noise; no neighbouring-screen samples.
// Restores close grain where one blurry source texel covers many pixels.
vec2 arenaGrain(vec2 coords, float frequency) {
    vec2 p = coords*frequency, f = fract(p);
#if defined(TERRAIN) && !defined(CEILING_ROOM)
    // The four hashes repeat every 128 cells. Keep the analytic derivative
    // at full resolution, even on the seam between two tiles.
    vec4 seeds=texelFetch(grainTile,ivec2(floor(p))&ivec2(127),0);
    float a=seeds.x,b=seeds.y,c=seeds.z,d=seeds.w;
#else
    vec2 cell = mod(floor(p),frequency), next = mod(cell+1.0,frequency);
    float a = grainSeed(cell), b = grainSeed(vec2(next.x,cell.y));
    float c = grainSeed(vec2(cell.x,next.y)), d = grainSeed(next);
#endif
    vec2 blend = f*f*(3.0-2.0*f);
    return 6.0*f*(1.0-f)*vec2(mix(b-a,d-c,blend.y),mix(c-a,d-b,blend.x));
}

void sampleArenaRelief(inout vec4 paint, vec4 response, out vec3 slope, out float ambientVisibility, out float keyVisibility, out int reliefPanel) {
    slope = vec3(0.0);
    ambientVisibility = 1.0;
    keyVisibility = 1.0;
    reliefPanel = -1;
    vec3 dx = dFdx(world), dy = dFdy(world);
    vec2 ux = dFdx(uv), uy = dFdy(uv);
    vec3 area = cross(dx,dy);
    float areaSize = length(area);
    float footprint = max(length(ux),length(uy));
    float fade = (1.0-smoothstep(.018,.075,footprint))*(1.0-smoothstep(30.0,85.0,length(eye-world)));
    if (fade <= 0.0 || areaSize < 1e-12 || abs(ux.x*uy.y-ux.y*uy.x) < 1e-16) return;

    // UV gradients per world metre, including mirrored and stretched tiles.
    vec3 face = area/areaSize;
    vec3 sx = cross(dy,face)/areaSize, sy = cross(face,dx)/areaSize;
    vec3 gradU = sx*ux.x + sy*uy.x, gradV = sx*ux.y + sy*uy.y;
    vec3 view = normalize(eye-world);
    float facing = dot(face,view);
    float density = max(max(length(gradU),length(gradV)),1e-6);
    float strength = arenaReliefStrength();
    float depth = min(.22,response.x/density)*strength*fade;
    float marchDepth = depth*smoothstep(.035,.22,facing);
    bool tiled = (int(-surfaceState.z) & 1) == 0;

    // March from the top of the relief to its first intersection, then
    // interpolate between the two samples that bracket the surface.
    vec2 hit = uv;
    if (tiled && marchDepth > 0.0) {
        vec2 ray = -vec2(dot(gradU,view),dot(gradV,view))*marchDepth/max(facing,.24);
        // Limit the search to the number of resolvable height samples
        // along the ray, including when filtering a distant or tiny tile.
        vec2 texel=max(1.0/vec2(textureSize(texture1,0)),max(abs(ux),abs(uy)));
        float layers = min(mix(16.0,7.0,clamp(facing,0.0,1.0)),max(2.0,length(ray/texel)));
        vec2 stepUV = ray/layers;
        hit -= .4*ray; // anchor the middle of the relief to the painted surface
        float gap = 1.0-textureGrad(texture1,hit,ux,uy).r;
        for (int i=1; i<=16 && gap>0.0; i++) {
            hit += stepUV;
            float h = textureGrad(texture1,hit,ux,uy).r;
            float nextGap = 1.0-float(i)/layers-h;
            if (nextGap <= 0.0) hit -= stepUV*(-nextGap/max(gap-nextGap,1e-7));
            gap = nextGap;
        }
        paint.rgb = textureGrad(texture0,hit,ux,uy).rgb;
    }
    vec4 field = textureGrad(texture1,hit,ux,uy);
    ambientVisibility = mix(1.0,field.a,fade*strength);
    vec2 gradient = (field.gb-vec2(128.0/255.0))*vec2(textureSize(texture1,0));
    slope = depth*(gradient.x*gradU + gradient.y*gradV);
    float grainWeight = 1.0-smoothstep(.24,.85,footprint*128.0);
    if (grainWeight>0.0) {
        vec2 grain = arenaGrain(hit,128.0)*response.y*grainWeight*strength*fade;
        slope += (grain.x*gradU + grain.y*gradV)/density;
    }
    slope /= max(1.0,length(slope)/1.15);
    // Trace once towards the local key. A ridge blocking one ceiling
    // panel must not suppress light arriving from another direction.
    if (!tiled) return;
    vec3 key = outsideKey();
    float nearest = 1e12;
    for (int i=0; i<int(panelCount); i++) {
        vec3 delta = panels[i].xyz-world;
        vec3 local=windowSpace(i,delta);
        if (skyOrbit.w>.5 && length(local.xz)>=1.48*(local.y+.55*abs(panels[i].w))) continue;
        float d2 = dot(delta,delta);
        if (local.y>.03 && d2<nearest) {
            nearest=d2; key=delta*inversesqrt(d2); reliefPanel=i;
        }
    }
    float keyFacing = dot(face,key);
    if (keyFacing > .06) {
        vec2 ray = vec2(dot(gradU,key),dot(gradV,key))*depth/max(keyFacing,.18);
        float blocker = 0.0;
        for (int j=1; j<=4; j++) {
            float rise = .09*float(j);
            float h = textureGrad(texture1,hit+ray*rise,ux,uy).r;
            blocker = max(blocker,h-field.r-rise);
        }
        keyVisibility = 1.0-.60*fade*strength*smoothstep(.04,.28,blocker);
    }
}
`
