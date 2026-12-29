package main

import rl "github.com/gen2brain/raylib-go/raylib"

// Static, material-space work is done once per atlas, before the camera
// starts moving. Leave the original (possibly repainted) albedo untouched.
const crowdCoatingFragment = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0,heightMap,garmentMask;
uniform vec2 finish; // rigid Chaos cracks, ice
out vec4 pixel;
` + smithFractures + `
void main() {
    vec2 uv=fragTexCoord;
    vec4 detail=texture(texture0,uv);
    float polish=texture(heightMap,uv).a;
    float cracks=finish.x>1.5 ? texture(garmentMask,uv).r : finish.x;
    vec2 damage=plateFracture(uv)*smoothstep(.30,.36,polish)*cracks;
    float bevel=.92+dot(detail.rg-vec2(.502),vec2(-.24,.35));
    float add=.06*damage.y*bevel;
    if(finish.y>0.0){
        vec2 cells=uv*vec2(11,17);
        float ice=1.0-smoothstep(.07,.61,detail.a);
        add+=ice*.18*iceInterior(cells,length(fwidth(cells))).x;
    }
    pixel=vec4((1.0-.79*damage.x+.20*damage.y)*bevel/1.6,add,polish,detail.b);
}`

// The load viewer has a fixed sun and sky, no world shadow receivers and
// no moving lamps. In its lower resolution tier evaluate their response
// on the animated vertices, leaving texture/material detail in UV space.
const crowdActorVertex = `#version 330
in vec3 vertexPosition, vertexNormal;
in vec2 vertexTexCoord,vertexTexCoord2;
uniform sampler2D texture1;
uniform vec3 surfaceState;
uniform float liftPlates;
uniform mat4 mvp,matModel,matNormal;
uniform vec3 eye;
uniform vec2 chaos; // arm glow and time
uniform float shell;
out vec2 uv;
out vec3 light;
out vec3 highlights;
void main(){
    uv=vertexTexCoord;
    vec3 world=(matModel*vec4(vertexPosition,1)).xyz;
    vec3 n=normalize(mat3(matNormal)*vertexNormal);
    vec3 v=normalize(eye-world);
    const vec3 sun=vec3(-0.526,0.780,-0.339);
    float lit=max(0.0,dot(n,sun));
    float rim=1.0-abs(dot(n,v));
    float wave=0.5+0.5*sin(8.0*vertexPosition.y-chaos.y*9.0+vertexPosition.x*3.0);
    light=sqrt(mix(vec3(.18,.13,.10),vec3(.38,.48,.64),n.y*.5+.5)
               +lit*vec3(2.10,1.66,1.19)+chaos.x*vec3(.42,.11,.02)*(.5+wave));
    highlights=vec3(pow(max(0.0,dot(n,normalize(v+sun))),24.0),rim*rim,wave);
    vec3 p=vertexPosition+vertexNormal*(shell*(.015+.055*wave*wave));
    if(shell==0.0 && liftPlates>0.0 && surfaceState.y>=4.0)
        p+=normalize(vertexNormal)*(.018*textureLod(texture1,uv,0.0).r*vertexTexCoord2.x);
    gl_Position=mvp*vec4(p,1);
}`

const crowdActorFragment = `#version 330
in vec2 uv;
in vec3 light,highlights;
uniform sampler2D texture0,coating;
uniform vec4 colDiffuse;
uniform vec3 surfaceState;
uniform float shell;
out vec4 pixel;
void main() {
    pixel=texture(texture0,uv)*colDiffuse;
    if(surfaceState.x==1.0) pixel.a=colDiffuse.a;
    if(surfaceState.x==2.0){ if(pixel.a<.5) discard; pixel.a=1.0; }
    if(pixel.a<.01) discard;
    if(shell>0.0){pixel=vec4(1.0,.34,.075,pixel.a*(.36+.20*highlights.z));return;}
    if(surfaceState.y==1.0 || surfaceState.x==5.0) return;
    vec3 base=pixel.rgb;
    if(surfaceState.y>=4.0){
        vec4 coat=texture(coating,uv);
        base=base*(1.6*coat.r)+coat.g+coat.b*(.25*highlights.x+.11*highlights.y)*mix(vec3(1),base,coat.a);
    }
    pixel.rgb=base*light;
}`

type crowdLighting struct {
	shader                  rl.Shader
	eye, chaos, shell, lift int32
}

func newCrowdLighting() crowdLighting {
	sh := rl.LoadShaderFromMemory(crowdActorVertex, crowdActorFragment)
	if sh.ID != 0 && sh.ID != rl.GetShaderIdDefault() {
		sh.UpdateLocation(rl.ShaderLocMapEmission, rl.GetShaderLocation(sh, "coating"))
	}
	return crowdLighting{sh, rl.GetShaderLocation(sh, "eye"), rl.GetShaderLocation(sh, "chaos"), rl.GetShaderLocation(sh, "shell"), rl.GetShaderLocation(sh, "liftPlates")}
}

func bakeCrowdCoatings(models []*geometry) bool {
	sh := rl.LoadShaderFromMemory("", crowdCoatingFragment)
	if sh.ID == 0 || sh.ID == rl.GetShaderIdDefault() {
		return false
	}
	defer rl.UnloadShader(sh)
	heightLoc, finishLoc := rl.GetShaderLocation(sh, "heightMap"), rl.GetShaderLocation(sh, "finish")
	maskLoc := rl.GetShaderLocation(sh, "garmentMask")
	for _, outfit := range models {
		for _, g := range []*geometry{outfit, outfit.chaosForm} {
			if g == nil {
				continue
			}
			for _, model := range []rl.Model{g.model, g.weapons[0], g.weapons[1]} {
				for _, m := range model.GetMaterials() {
					finish := int(m.Params[3])
					if finish&^crackedFinishFlag < lameFinish {
						continue
					}
					slot := m.GetMap(rl.MapEmission)
					if slot.Texture.ID != 0 {
						return false
					}
					src := m.GetMap(rl.MapNormal).Texture
					height := m.GetMap(rl.MapMetalness).Texture
					size := max(src.Width, src.Height)
					if size == 0 || height.ID == 0 {
						return false
					}
					// Sufficient UV resolution for the narrow fracture lips;
					// a user-supplied 4K albedo does not require a 4K cache.
					extent := min(512, max(256, size))
					target := rl.LoadRenderTexture(max(1, src.Width*extent/size), max(1, src.Height*extent/size))
					if !rl.IsRenderTextureValid(target) {
						rl.UnloadRenderTexture(target)
						return false
					}
					var flags [2]float32
					if finish&crackedFinishFlag != 0 {
						flags[0] = 1
						if m.GetMap(rl.MapRoughness).Texture.ID != 0 {
							flags[0] = 2
						}
					}
					if finish&^crackedFinishFlag == luminousReliefFinish {
						flags[1] = 1
					}
					rl.BeginTextureMode(target)
					rl.BeginShaderMode(sh)
					rl.DisableColorBlend()
					rl.SetShaderValue(sh, finishLoc, flags[:], rl.ShaderUniformVec2)
					rl.SetShaderValueTexture(sh, heightLoc, height)
					if flags[0] == 2 {
						rl.SetShaderValueTexture(sh, maskLoc, m.GetMap(rl.MapRoughness).Texture)
					}
					rl.DrawTexturePro(src, rl.NewRectangle(0, 0, float32(src.Width), -float32(src.Height)), rl.NewRectangle(0, 0, float32(target.Texture.Width), float32(target.Texture.Height)), rl.Vector2{}, 0, rl.White)
					rl.EndShaderMode()
					rl.EnableColorBlend()
					rl.EndTextureMode()
					// Transfer the colour attachment to the owning model.
					// Release the framebuffer and its temporary depth buffer.
					slot.Texture = target.Texture
					target.Texture = rl.Texture2D{}
					rl.UnloadRenderTexture(target)
					trilinear.apply(&slot.Texture, "")
				}
			}
		}
	}
	return true
}

func (l *crowdLighting) draw(g *geometry, cam rl.Camera3D, pos rl.Vector3, facing float32, transformed bool, seconds float64) {
	lift := float32(0)
	if drawDisplaced {
		lift = 1
	}
	rl.SetShaderValue(l.shader, l.lift, []float32{lift}, rl.ShaderUniformFloat)
	rl.SetShaderValue(l.shader, l.eye, []float32{cam.Position.X, cam.Position.Y, cam.Position.Z}, rl.ShaderUniformVec3)
	glow := float32(0)
	if transformed {
		glow = 1
	}
	rl.SetShaderValue(l.shader, l.chaos, []float32{glow, float32(seconds)}, rl.ShaderUniformVec2)
	if !transformed {
		g.drawActor(pos, facing)
		return
	}
	// Draw the shell first so even double-sided armour covers its interior.
	rl.DisableDepthMask()
	rl.SetCullFace(0) // RL_CULL_FACE_FRONT
	rl.SetShaderValue(l.shader, l.shell, []float32{1}, rl.ShaderUniformFloat)
	g.drawActorMeshes(pos, facing, true)
	rl.SetShaderValue(l.shader, l.shell, []float32{0}, rl.ShaderUniformFloat)
	rl.SetCullFace(1)
	rl.EnableDepthMask()
	g.drawActor(pos, facing)
	if g.armFire.ID != 0 {
		g.drawArmFire(cam, g.armFireZones(pos, facing), seconds)
	}
}
