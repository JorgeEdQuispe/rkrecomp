package main

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Periodic grain and overlapping caps give the cooling clasts a rounded
// crown and a broken rim. Generate the tile once at upload, not per frame.
func lavaNoise(x, y float64, period int) float64 {
	x, y = x*float64(period), y*float64(period)
	i, j := int(math.Floor(x)), int(math.Floor(y))
	u, v := x-float64(i), y-float64(j)
	u, v = u*u*(3-2*u), v*v*(3-2*v)
	at := func(i, j int) float64 {
		return float64(cloudHash(i&(period-1), j&(period-1), 0, period)>>8) / (1 << 24)
	}
	return (1-v)*((1-u)*at(i, j)+u*at(i+1, j)) + v*((1-u)*at(i, j+1)+u*at(i+1, j+1))
}

func lavaClasts(x, y float64, period int) float64 {
	x, y = x*float64(period), y*float64(period)
	i, j := int(math.Floor(x)), int(math.Floor(y))
	var height float64
	for b := j - 1; b <= j+1; b++ {
		for a := i - 1; a <= i+1; a++ {
			h := cloudHash(a&(period-1), b&(period-1), period, 91)
			dx := x - float64(a) - .15 - .7*float64(byte(h))/255
			dy := y - float64(b) - .15 - .7*float64(byte(h>>8))/255
			radius := .20 + .46*float64(byte(h>>16))/255
			height = max(height, 1-(dx*dx+1.4*dy*dy)/(radius*radius))
		}
	}
	return height
}

func lavaReliefTexture() rl.Texture2D {
	const size = 256
	im := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			u, v := (float64(x)+.5)/size, (float64(y)+.5)/size
			u += .062 * (lavaNoise(u, v, 8) - .5)
			v += .057 * (lavaNoise(u+.41, v, 8) - .5)
			grain := .65*lavaNoise(u, v, 64) + .35*lavaNoise(u, v, 128)
			raft := max(lavaClasts(u, v, 8), .58*lavaClasts(v, u, 16))
			fold := 1 - math.Abs(2*lavaNoise(u, v, 32)-1)
			crust := min(1, raft*3.5)
			height := .11*fold + .12*grain + raft*(.65+.11*grain)
			i := im.PixOffset(x, y)
			im.Pix[i] = byte(255 * min(1, height))
			im.Pix[i+1] = byte(255 * crust)
			im.Pix[i+2] = byte(255 * (.6*lavaNoise(u, v, 8) + .4*fold))
			im.Pix[i+3] = byte(255 * grain)
		}
	}
	tex := menuTexture(im)
	if tex.ID != 0 {
		rl.SetTextureWrap(tex, rl.WrapRepeat)
		trilinear.apply(&tex, "")
	}
	return tex
}

const moltenSurfaceShader = `
// Slow swells run beneath the drifting clasts. All offsets are in metres.
float lavaSwell(vec2 p,float t) {
    return .075*sin(dot(p,vec2(1.05,.64))-.51*t+.55*sin(.76*p.y))
          +.039*sin(dot(p,vec2(-.68,1.45))-.34*t);
}
vec4 lavaSample(vec2 p,float t,vec2 dx,vec2 dy) {
    vec2 drift=p-vec2(.039,.021)*t;
    drift+=.13*sin(drift.yx*vec2(1.73,1.26)+vec2(.10,-.085)*t);
    return textureGrad(texture1,drift/5.2,dx,dy);
}
vec2 lavaReliefHit(vec2 base,vec2 slope,float t,vec2 dx,vec2 dy) {
    // Intersect the view ray with both wave and clast heights. The cooled
    // lumps occlude the liquid behind them rather than sliding over it.
    float z=.32, lastGap=1.0;
    vec2 p=base;
    for(int step=0;step<15;step++,z-=.032) {
        p=base+slope*z;
        float gap=z-lavaSwell(p,t)-.19*lavaSample(p,t,dx,dy).r;
        if(gap<=0.0) {
            z+=.032*clamp(-gap/max(.0001,lastGap-gap),0.0,1.0);
            break;
        }
        lastGap=gap;
    }
    return base+slope*z;
}
vec3 moltenSurface(vec3 paint,vec3 pos,float t,bool metal) {
    vec3 face=normalize(cross(dFdx(pos),dFdy(pos)));
    vec3 tangent=abs(face.y)>.65 ? vec3(1,0,0) : normalize(cross(vec3(0,1,0),face));
    tangent=normalize(tangent-face*dot(tangent,face));
    vec3 bitangent=cross(tangent,face);
    vec2 p=vec2(dot(pos,tangent),dot(pos,bitangent));
    float pooled=smoothstep(.22,.90,abs(face.y));
    // Stretch the melt along the falling stream. Slag gathers in the
    // calmer pool rather than forming round stones up the chute.
    float flowScale=metal ? mix(.38,1.0,pooled) : 1.0;
    p.y*=flowScale;
    vec2 dx=dFdx(p)/5.2,dy=dFdy(p)/5.2;
    vec3 view=normalize(eye-pos);
    float strength=arenaReliefStrength();
    // A metal pour has a smoother meniscus and a thin skin of slag,
    // rather than the thick rafts of basalt in a lava channel.
    if(metal) strength*=.42;
    if(strength>0.0) {
        vec2 slope=vec2(dot(view,tangent),dot(view,bitangent))/max(.23,dot(view,face));
        slope.y*=flowScale;
        p=lavaReliefHit(p,strength*slope,t,dx,dy);
    }
    vec4 field=lavaSample(p,t,dx,dy);
    vec3 n=face;
    if(strength>0.0) {
        float h=lavaSwell(p,t)+.19*field.r;
        vec2 u=p+vec2(.022,0),v=p+vec2(0,.022);
        vec2 grad=(vec2(lavaSwell(u,t)+.19*lavaSample(u,t,dx,dy).r,
                        lavaSwell(v,t)+.19*lavaSample(v,t,dx,dy).r)-h)/.022;
        n=normalize(face-strength*(tangent*grad.x+bitangent*grad.y*flowScale));
    }
    vec3 key=normalize(vec3(-.60,.65,.46));
    float side=max(0.0,dot(n,key));
    float core=smoothstep(.33,.90,field.b+.1*sin(dot(p,vec2(1.6,.7))-.24*t));
    if(metal) {
        float ripple=.5+.5*sin(p.y*4.2+.9*sin(p.x*1.7)-t*.36);
        float heat=clamp(.21+.57*core+.16*ripple+.12*paint.g+.18*(1.0-pooled),0.0,1.0);
        vec3 iron=mix(vec3(.98,.42,.018),vec3(1.0,.97,.42),heat);
        float slag=smoothstep(.54,.83,field.r)*mix(.30,1.0,pooled);
        vec3 scale=mix(vec3(.44,.21,.082),vec3(.70,.37,.12),side);
        float glint=pow(max(0.0,dot(n,normalize(key+view))),34.0);
        return mix(iron,scale,slag*.87)+glint*vec3(.18,.17,.13);
    }
    vec3 liquid=mix(vec3(.80,.19,.019),vec3(1.0,.72,.19),core);
    vec3 basalt=mix(vec3(.105,.071,.069),vec3(.32,.215,.175),field.a+.20*paint.r);
    basalt*=.50+1.10*side;
    basalt+=vec3(.31,.068,.015)*(1.0-smoothstep(.22,.65,field.r));
    float shine=pow(max(0.0,dot(n,normalize(key+view))),20.0);
    return mix(liquid*(.86+.14*side),basalt,field.g)+vec3(.27,.16,.085)*shine;
}`

// StageC's FXDT is a repeating grey modulation map with its own UVs. Keep
// it in the shade pass, separate from the islands' painted ground and from
// the enhanced molten material. The phase must rewind with the level.
func (g *geometry) bindLavaRipple() {
	mats := g.detail.GetMaterials()
	for i := range mats {
		if mats[i].Params[3] != -arenaLavaRipple {
			continue
		}
		if g.lavaRipple.ID == 0 {
			sh := rl.LoadShaderFromMemory("", lavaRippleFragment)
			if sh.ID == 0 || sh.ID == rl.GetShaderIdDefault() {
				return
			}
			g.lavaRipple = sh
			g.rippleTime = rl.GetShaderLocation(sh, "seconds")
		}
		mats[i].Shader = g.lavaRipple
	}
}

const lavaRippleFragment = `#version 330
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform float seconds;
out vec4 finalColor;
void main() {
    // Integral periods keep the displacement continuous across UV repeats.
    vec2 p=fragTexCoord;
    vec2 phase=6.2831853*p;
    vec2 swell=sin(phase.yx*vec2(2,3)+seconds*vec2(.63,-.47));
    vec2 curl=sin(phase.xy*vec2(4,5)+1.2*swell+seconds*vec2(-.83,.72));
    vec2 drift=seconds*vec2(.011,-.006);
    vec2 offset=.023*swell+.009*curl;
    vec4 tile=texture(texture0,p+offset+drift);
    finalColor=tile*colDiffuse*fragColor;
}`
