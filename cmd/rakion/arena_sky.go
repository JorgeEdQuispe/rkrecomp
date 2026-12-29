package main

import (
	"image"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const skyCycleSeconds = 360
const weatherCycleSeconds = 205
const cloudSize = 64

// Compressed orbital calendar, in game days from the initial noon.
type apsis struct {
	peak, period, maxRatio float64
}

var nearSun = apsis{1.81, 5, 1.034}
var nearMoon = apsis{2.34, 7, 1.14}

func (a apsis) nextPeak(seconds float64) float64 {
	first, period := a.peak*skyCycleSeconds, a.period*skyCycleSeconds
	return first + max(0, math.Ceil((seconds-first)/period))*period
}

// Diameter varies over the whole orbit. The shorter glow window singles
// out the closest dawn/night without a hard transition on either side.
func (a apsis) appearance(seconds float64) (diameter, glow float32) {
	offset := math.Remainder(seconds/skyCycleSeconds-a.peak, a.period)
	near := .5 + .5*math.Cos(2*math.Pi*offset/a.period)
	t := max(0, 1-math.Abs(offset)/.24)
	return float32(1 + (a.maxRatio-1)*near), float32(t * t * (3 - 2*t))
}

func skyDiscs(seconds float64) [4]float32 {
	sun, gold := nearSun.appearance(seconds)
	moon, silver := nearMoon.appearance(seconds)
	return [4]float32{sun, moon, gold, silver}
}

func cloudHash(x, y, z, seed int) uint32 {
	h := uint32(x)*73856093 ^ uint32(y)*19349663 ^ uint32(z)*83492791 ^ uint32(seed)
	h ^= h >> 16
	h *= 0x85ebca6b
	return h ^ (h >> 13)
}

// Smooth weights for the two neighbouring grid points along one axis.
func cloudWeights(i, scale int) [2]float32 {
	f := float32(i%scale) / float32(scale)
	f = f * f * (3 - 2*f)
	return [2]float32{1 - f, f}
}

// Distance to a periodic set of jittered centres supplies the rounded lobes
// of cumulus banks. The red channel supplies larger-scale weather variation.
func cloudBillow(x, y, z int) byte {
	const cell = 8
	best := float32(3)
	for dz := -1; dz <= 1; dz++ {
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				h := cloudHash((x/cell+dx+8)%8, (y/cell+dy+8)%8, (z/cell+dz+8)%8, 19)
				fx := float32(dx) + float32(byte(h))/256 - float32(x%cell)/cell
				fy := float32(dy) + float32(byte(h>>8))/256 - float32(y%cell)/cell
				fz := float32(dz) + float32(byte(h>>16))/256 - float32(z%cell)/cell
				best = min(best, fx*fx+fy*fy+fz*fz)
			}
		}
	}
	return byte(255 * (1 - min(1, math.Sqrt(float64(best)))))
}

// A seamless 3D density field in 8x8 slices. The one-texel gutters allow
// hardware interpolation across each slice's periodic boundaries.
func cloudAtlas() *image.NRGBA {
	const tile = cloudSize + 2
	img := image.NewNRGBA(image.Rect(0, 0, 8*tile, 8*tile))
	for z := 0; z < cloudSize; z++ {
		for y := -1; y <= cloudSize; y++ {
			for x := -1; x <= cloudSize; x++ {
				var value float32
				xx, yy := (x+cloudSize)%cloudSize, (y+cloudSize)%cloudSize
				for octave, period := range [...]int{4, 8, 16, 32} {
					scale := cloudSize / period
					gx, gy, gz := xx/scale, yy/scale, z/scale
					wx, wy, wz := cloudWeights(xx, scale), cloudWeights(yy, scale), cloudWeights(z, scale)
					for k := 0; k < 8; k++ {
						dx, dy, dz := k&1, (k>>1)&1, k>>2
						hash := cloudHash((gx+dx)%period, (gy+dy)%period, (gz+dz)%period, period)
						w := float32(hash>>8) / 16777216 * wx[dx] * wy[dy] * wz[dz]
						value += w / float32(int(1)<<octave)
					}
				}
				i := img.PixOffset((z%8)*tile+x+1, (z/8)*tile+y+1)
				img.Pix[i], img.Pix[i+1], img.Pix[i+3] = byte(value*(255/1.875)), cloudBillow(xx, yy, z), 255
			}
		}
	}
	return img
}

const skyVertex = `#version 330
in vec3 vertexPosition;
uniform vec3 forwardRay,rightRay,upRay;
out vec3 sight;
void main() {
    vec2 clip=vertexPosition.xy*vec2(1,-1);
    sight=forwardRay+clip.x*rightRay+clip.y*upRay;
    gl_Position=vec4(clip,.9999999,1);
}`

const skyFragment = `#version 330
in vec3 sight;
uniform vec3 solar;
uniform float cloudCover;
uniform vec3 observer;
out vec4 pixel;
` + icefieldSkylight + skyAccessShader + skyRadiance + `
void main() {
    vec3 d=normalize(sight);
    vec3 sky=skyColor(d,solar);
    if(iceHall>.5) sky=hallAir(sky,observer,d,1000.0,solar,cloudCover);
    sky=passageAir(sky,observer,d,1000.0,solar,cloudCover);
    pixel=vec4(sky,1);
}`

// The view outside and through roof glass uses the same sky and wind.
const skyRadiance = `
uniform sampler2D cloudNoise;
uniform vec3 wind;
uniform vec4 discs; // apparent diameters, solar and lunar event envelopes
vec2 sliceUV(float z,vec2 xy) {
    return (vec2(mod(z,8.0),floor(z/8.0))*66.0+xy*64.0+1.5)/528.0;
}
vec2 volume(vec3 p) {
    vec3 q=fract(p.xzy);
    float z=q.z*64.0, k=floor(z);
    return mix(textureLod(cloudNoise,sliceUV(k,q.xy),0).rg,
               textureLod(cloudNoise,sliceUV(mod(k+1.0,64.0),q.xy),0).rg,fract(z));
}
float density(vec3 p) {
    float h=(p.y-1.0)/.52;
    float shape=smoothstep(0.0,.20,h)*(1.0-smoothstep(.45,1.0,h));
    vec3 q=p*vec3(.38,.59,.38)+wind;
    vec2 bank=volume(q), curls=volume(2.9*(q-wind)+wind.yzx);
    float threshold=mix(.73,.24,cloudCover);
    return max(0.0,(bank.r+.27*(bank.g-.48)+.19*(curls.g-.5)-threshold)*5.4-(1.0-shape)*.94);
}
float starField(vec3 d) {
    vec2 p=vec2(atan(d.z,d.x)*.15915494+.5,asin(clamp(d.y,-1.0,1.0))*.31830989+.5)*vec2(640,320);
    vec2 cell=floor(p);
    float seed=fract(sin(dot(cell,vec2(12.9898,78.233)))*43758.5453);
    float star=1.0-smoothstep(.03,.26,length(fract(p)-vec2(.5)));
    return smoothstep(.963,.998,seed)*star*smoothstep(.02,.30,d.y);
}
vec3 skyColor(vec3 d, vec3 solar) {
    float elev=clamp(d.y,0.0,1.0);
    float day=smoothstep(-.19,.23,solar.y);
    float dusk=1.0-smoothstep(.01,.39,abs(solar.y));
    float facing=max(dot(d,solar),0.0);
    float gold=discs.z*smoothstep(-.12,.10,solar.y)*(1.0-smoothstep(.32,.70,solar.y));
    vec3 horizon=mix(vec3(.135,.17,.24),vec3(.79,.86,.90),day);
    horizon=mix(horizon,vec3(.98,.54,.32),dusk*(.44+.54*facing));
    horizon=mix(horizon,vec3(1.0,.68,.36),gold*(.21+.58*pow(facing,3.0)));
    vec3 zenith=mix(vec3(.018,.037,.091),vec3(.17,.43,.72),day);
    zenith=mix(zenith,vec3(.20,.22,.41),dusk*.67);
    vec3 sky=mix(horizon,zenith,pow(elev,.58));
    float overcast=smoothstep(.62,1.0,cloudCover);
    sky=mix(sky,mix(vec3(.087,.105,.15),vec3(.59,.65,.71),day),overcast*.63);
    // Tight halo around a readable disc. Both pass through the cloud
    // volume below, so a thick bank still hides the solar surface.
    float disc=1.0-smoothstep(.00023,.00040,(1.0-facing)/(discs.x*discs.x));
    float halo=.17*pow(facing,30.0)+.22*pow(facing,620.0);
    float sunUp=smoothstep(-.035,.025,solar.y);
    vec3 sunlight=mix(vec3(1,.54,.22),vec3(1,.88,.65),smoothstep(.02,.55,solar.y));
    sunlight=mix(sunlight,vec3(1,.68,.30),gold*.68);
    sky+=(1.0-sky)*sunlight*halo*sunUp;
    float directTransmission=1.0;
    float moon=max(dot(d,-solar),0.0);
    vec3 lunar=-solar;
    // Art-directed base diameter for the gameplay FOV; the orbit still
    // changes that diameter by 14% between apogee and perigee.
    float lunarRadius=.040*discs.y;
    float separation=length(d-lunar);
    float limb=max(.00015,.65*fwidth(separation));
    float moonDisc=1.0-smoothstep(lunarRadius-limb,lunarRadius+limb,separation);
    float silver=discs.w*(1.0-day);
    sky+=(vec3(.05,.065,.12)+silver*vec3(.12,.15,.19))*pow(moon,95.0)*(1.0-day);
    sky+=starField(d)*.72*(1.0-day)*(1.0-moonDisc);
    if (moonDisc>0.0) {
        // Local disc coordinates keep the lunar seas attached to the face
        // rather than to screen pixels as the camera and moon move.
        vec3 east=normalize(cross(vec3(0,1,0),lunar));
        vec2 uv=vec2(dot(d,east),dot(d,cross(lunar,east)))/lunarRadius;
        float maria=volume(vec3(uv*.22, .37)).r;
        float highlands=volume(vec3(uv*.83,.61)).g;
        float albedo=.70+.27*smoothstep(.36,.63,maria)+.10*highlands-.12*dot(uv,uv);
        vec3 pearl=mix(vec3(.80,.86,.98),vec3(.99,.82,.62),silver*(1.0-smoothstep(.05,.46,lunar.y)));
        sky=mix(sky,pearl*albedo,moonDisc*(1.0-day));
    }
    // Integrate through a layer with actual thickness. Samples toward the
    // light darken the inside of a bank while its exposed rim stays bright.
    if (d.y>.018 && cloudCover>.001) {
        float stride=.52/(18.0*d.y);
        vec3 p=d*(1.0/d.y+.5*stride);
        vec3 key=normalize(vec3(solar.x*(2.0*day-1.0),.20+abs(solar.y),solar.z*(2.0*day-1.0)));
        vec3 shade=mix(vec3(.055,.082,.15),vec3(.46,.55,.65),day);
        vec3 bright=mix(vec3(.18,.23,.35),vec3(.99,.985,.95),day);
        bright=mix(bright,vec3(1.0,.72,.53),dusk*.92);
        bright=mix(bright,shade,.30*overcast);
        bright=mix(bright,vec3(1,.80,.55),gold*(.26+.36*facing));
        bright+=silver*vec3(.05,.065,.085);
        float transmit=1.0;
        vec3 scattered=vec3(0);
        for(int j=0;j<18;j++,p+=d*stride) {
            float rho=density(p);
            if(rho<=.002) continue;
            float visibility=exp(-2.2*density(p+key*.09)-1.6*density(p+key*.23));
            float top=smoothstep(1.02,1.45,p.y);
            float alpha=1.0-exp(-7.5*rho*stride);
            scattered+=transmit*alpha*mix(shade,bright,clamp(.16+.71*visibility+.18*top,0.0,1.0));
            transmit*=1.0-alpha;
            if(transmit<.02) break;
        }
        float cloudLayer=smoothstep(.018,.16,d.y)*smoothstep(.001,.19,cloudCover);
        sky=mix(sky,scattered+transmit*sky,cloudLayer);
        directTransmission=mix(1.0,transmit,cloudLayer);
        // Forward scattering makes thin cloud edges glow toward the sun.
        sky+=(1.0-sky)*sunlight*sunUp*cloudLayer*1.3*transmit*(1.0-transmit)*pow(facing,100.0);
    }
    float glow=sunUp*sqrt(directTransmission)*pow(facing,680.0);
    sky=mix(sky,vec3(1.0,.83,.50),.58*glow);
    sky+=sunlight*disc*sunUp*5.0*max(0.0,directTransmission-.02);
    return sky;
}`

type skyRenderer struct {
	shader                          rl.Shader
	noise                           rl.Texture2D
	forward, right, up, solar, wind int32
	cover                           int32
	discs                           int32
	iceHall, observer               int32
	accessGrid                      int32
	passageScreen                   int32
	scenery                         sunUniforms
	attempted                       bool
}

func (s *skyRenderer) load() {
	if s.attempted {
		return
	}
	s.attempted = true
	s.shader = rl.LoadShaderFromMemory(skyVertex, skyFragment)
	if s.shader.ID == 0 || s.shader.ID == rl.GetShaderIdDefault() {
		return
	}
	loc := func(name string) int32 { return rl.GetShaderLocation(s.shader, name) }
	s.forward, s.right, s.up, s.solar, s.wind = loc("forwardRay"), loc("rightRay"), loc("upRay"), loc("solar"), loc("wind")
	s.cover = loc("cloudCover")
	s.discs = loc("discs")
	s.iceHall, s.observer = loc("iceHall"), loc("observer")
	s.accessGrid = loc("accessGrid")
	s.passageScreen = loc("passageScreen")
	s.scenery = findSunUniforms(s.shader)
	rl.EnableShader(s.shader.ID)
	rl.SetUniform(loc("cloudNoise"), []int32{0}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("sceneryDepth"), []int32{sceneryDepthUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("doorDepth"), []int32{doorDepthUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("accessMap"), []int32{skyAccessUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("passageAtlas"), []int32{passageUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.DisableShader()
	s.noise = menuTexture(cloudAtlas())
}

func (s *skyRenderer) close() {
	if s.noise.ID != 0 {
		rl.UnloadTexture(s.noise)
	}
	if s.shader.ID != 0 && s.shader.ID != rl.GetShaderIdDefault() {
		rl.UnloadShader(s.shader)
	}
}

func skySun(seconds float64) rl.Vector3 {
	a := 2 * math.Pi * math.Mod(seconds, skyCycleSeconds) / skyCycleSeconds
	noon := rl.Vector3Normalize(rl.NewVector3(-.62, .92, -.40))
	west := rl.Vector3Normalize(rl.Vector3CrossProduct(up, noon))
	return rl.Vector3Add(rl.Vector3Scale(noon, float32(math.Cos(a))), rl.Vector3Scale(west, float32(math.Sin(a))))
}

// Separate periods keep a given hour from always having the same weather.
// Plateaus at either end leave time to enjoy clear and overcast conditions.
func skyCloudCover(seconds float64) float32 {
	a := 2 * math.Pi * math.Mod(seconds, weatherCycleSeconds) / weatherCycleSeconds
	u := max(0, min(1, ((1-math.Cos(a))*.5-.13)/.74))
	return float32(u * u * (3 - 2*u))
}

func (g *geometry) hasSolarCycle() bool {
	return g != nil && (g.outdoors || len(g.ceiling.panels) > 0)
}

func (g *geometry) advanceSky(dt float32) string {
	if !g.hasSolarCycle() || g.skySpeed == 0 || dt <= 0 {
		return ""
	}
	before := g.skySeconds
	g.skySeconds += float64(dt) * float64(g.skySpeed)
	// Notify once, when the body has cleared the horizon and the colours
	// are still building. Speed changes and pauses do not repeat the notice.
	const lead = 12
	if nearSun.nextPeak(before+lead) < g.skySeconds+lead {
		return "Perihelio · Amanecer dorado. /sol indica dónde mirar."
	}
	if nearMoon.nextPeak(before+lead) < g.skySeconds+lead {
		return "Superluna · Luna llena en perigeo. /luna indica dónde mirar."
	}
	return ""
}

func (s *scene) setSkyOrbit() {
	var orbit [4]float32
	var cover float32
	var hall float32
	if !s.showSector && s.level.hasSolarCycle() {
		sun := skySun(s.level.skySeconds)
		orbit = [4]float32{sun.X, sun.Y, sun.Z, 0}
		cover = skyCloudCover(s.level.skySeconds)
		if s.level.outdoors {
			s.lights.sky.load()
			if s.lights.sky.noise.ID != 0 {
				orbit[3] = 1
				if s.level.hallSkylight && !s.classicLight {
					hall = 1
				}
				discs := skyDiscs(s.level.skySeconds)
				s.lights.uniform(s.lights.eventLight, discs[2:], rl.ShaderUniformVec2)
			}
		}
	}
	s.lights.uniform(s.lights.atmosphere, orbit[:], rl.ShaderUniformVec4)
	s.lights.scalar(s.lights.cloudCover, cover)
	s.lights.scalar(s.lights.iceHall, hall)
}

func (view *scene) drawSky(camera rl.Camera3D) {
	l, level := view.lights, view.level
	if l == nil || !level.outdoors || l.sky.noise.ID == 0 {
		return
	}
	s := &l.sky
	var grid rl.Vector4
	var hall float32
	if !view.classicLight {
		grid = level.sunShadow.grid
		s.scenery.set(s.shader, &level.sunShadow, level.skySeconds)
		if level.hallSkylight {
			hall = 1
		}
	}
	rl.SetShaderValue(s.shader, s.iceHall, []float32{hall}, rl.ShaderUniformFloat)
	rl.SetShaderValue(s.shader, s.accessGrid, []float32{grid.X, grid.Y, grid.Z, grid.W}, rl.ShaderUniformVec4)
	f := rl.Vector3Normalize(rl.Vector3Subtract(camera.Target, camera.Position))
	r := rl.Vector3Normalize(rl.Vector3CrossProduct(f, camera.Up))
	p := rl.GetMatrixProjection()
	set := func(loc int32, v rl.Vector3) {
		rl.SetShaderValue(s.shader, loc, []float32{v.X, v.Y, v.Z}, rl.ShaderUniformVec3)
	}
	set(s.forward, f)
	set(s.right, rl.Vector3Scale(r, 1/p.M0))
	set(s.up, rl.Vector3Scale(rl.Vector3CrossProduct(r, f), 1/p.M5))
	set(s.solar, skySun(level.skySeconds))
	set(s.observer, camera.Position)
	setSkyWeather(s.shader, s.wind, s.discs, level.skySeconds, camera.Position)
	rl.SetShaderValue(s.shader, s.cover, []float32{skyCloudCover(level.skySeconds)}, rl.ShaderUniformFloat)
	rl.BeginShaderMode(s.shader)
	rl.DisableDepthMask()
	rl.DrawTexturePro(s.noise, rl.NewRectangle(0, 0, float32(s.noise.Width), float32(s.noise.Height)), rl.NewRectangle(-1, -1, 2, 2), rl.Vector2{}, 0, rl.White)
	rl.EndShaderMode()
	rl.EnableDepthMask()
}

func setSkyWeather(shader rl.Shader, wind, discs int32, seconds float64, eye rl.Vector3) {
	d := skyDiscs(seconds)
	rl.SetShaderValue(shader, discs, d[:], rl.ShaderUniformVec4)
	t := float32(math.Mod(seconds, 2000) / 2000)
	rl.SetShaderValue(shader, wind, []float32{.24 + t + eye.X*.00014, .37, .53 + 2*t + eye.Z*.00014}, rl.ShaderUniformVec3)
}
