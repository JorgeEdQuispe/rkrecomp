package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Orthonormal light-space axes shared by both passes. The shadow camera
// follows the actor; its fixed, small footprint preserves weapon silhouettes.
const sunSpace = `
const vec3 sun = normalize(vec3(-0.62, 0.92, -0.40));
uniform vec4 skyOrbit; // solar direction and whether the level has an outdoor sky
vec3 outsideKey() { return skyOrbit.w > .5 ? (skyOrbit.y>=0.0 ? skyOrbit.xyz : -skyOrbit.xyz) : sun; }
uniform vec4 panelKey; // hero-to-panel direction, index of shadow-casting panel
#if (defined(TERRAIN) || defined(CREATURE)) && !defined(CEILING_ROOM)
const float panelCount=0.0;
#else
uniform float panelCount;
#endif
bool panelCastsShadow() { return panelCount > 0.5 && panelKey.w >= 0.0; }
vec3 shadowAxis() { return panelCastsShadow() ? panelKey.xyz : outsideKey(); }
vec3 shadowSide(vec3 axis) {
    return normalize(cross(panelCastsShadow() && abs(axis.z)<.95 ? vec3(0,0,1) : vec3(0,1,0), axis));
}
uniform vec4 shadowRegion;
vec3 lightSpace(vec3 p) {
    vec3 d = p - shadowRegion.xyz;
    vec3 axis = shadowAxis(), side = shadowSide(axis);
    return vec3(dot(d,side),dot(d,cross(axis,side)),-dot(d,axis)*0.30) / max(shadowRegion.w,0.01);
}
`

// Both passes sample the same traveling crests relative to the actor.
const auraWave = `
uniform vec4 chaosAura; // sample weight, shell width, wave phase, blur offset
uniform vec4 chaosTint; // RGB of the class aura, W enables the smith's arm fire
uniform vec4 chaosSource; // feet in world space, character height (zero when inactive)
uniform float auraStrength; // reduced for the full-meter glow on the standard model
uniform vec4 fireZones[4]; // posed world-space centers and radii
float armHeat(vec3 p) {
    float heat = 0.0;
    if (chaosTint.w > 0.0) {
        for (int i=0; i<4; i++) {
            vec3 d = p - fireZones[i].xyz;
            float r = fireZones[i].w;
            if (r > 0.0) heat = max(heat,1.0-smoothstep(0.25,1.0,dot(d,d)/(r*r)));
        }
    }
    return heat;
}
float waveAt(vec3 worldPos) {
    vec3 p = worldPos - chaosSource.xyz;
    float phase = chaosAura.z;
    if (auraStrength < 1.0) return 0.5 + 0.5*sin(7.0*p.y - phase);
    float twist = 1.65 * sin(3.0*phase + 3.6*p.x - 2.8*p.z + p.y);
    float surge = sin(9.0*p.y + 2.0*p.x - 5.0*phase + twist);
    float backwash = sin(6.0*p.y - 4.5*p.x + 2.7*p.z + 4.0*phase);
    return smoothstep(-0.73, 0.83, 0.73*surge + 0.27*backwash);
}
`

// Geometry derivatives provide a face normal even for a static BM imported
// without normals. Textured OBJ and GLB materials retain their base colour.
const vertexShader = "#version 330\n" + actorVertexBody
const crowdSceneVertex = "#version 330\n#define CROWD_INSTANCES\n" + actorVertexBody
const actorVertexBody = `
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec2 vertexTexCoord;
in vec2 vertexTexCoord2;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
uniform mat4 matNormal;
#ifdef CROWD_INSTANCES
in mat4 instanceTransform;
uniform int drawInstances;
#endif
out vec3 worldNormal;
out vec2 uv;
out vec4 tint;
out vec3 world;
out vec3 liftWorld;
out vec3 vialLocal;
uniform sampler2D texture1; // smith displacement height
uniform float shadowPass;
uniform float enhancedMaterials;
uniform vec3 surfaceState; // BM coverage, finish, cracked Chaos armour
` + sunSpace + auraWave + `
#if defined(CREATURE) && defined(CROWD_INSTANCES)
out vec3 vertexSky;
` + skyVisibilityShader + surfaceVisibilityGLSL + `
#endif
void main() {
    uv = vertexTexCoord;
    vialLocal = vertexPosition;
    tint = vertexColor;
    vec3 position = vertexPosition;
    vec3 lift = vec3(0.0);
    if (enhancedMaterials > 1.5 && surfaceState.y >= 4.0 && chaosAura.y == 0.0) {
        float height = textureLod(texture1, uv, 0.0).r;
        lift = vertexNormal * inversesqrt(max(dot(vertexNormal,vertexNormal),1e-12)) * (0.018*height*vertexTexCoord2.x);
        position += lift;
    }
    liftWorld = mat3(matModel)*lift;
    world = (matModel * vec4(position, 1.0)).xyz;
    vec3 n = mat3(matNormal) * vertexNormal;
    worldNormal = n * inversesqrt(max(dot(n,n), 1e-12));
    gl_Position = shadowPass > 0.5 ? vec4(lightSpace(world),1.0) : mvp * vec4(position, 1.0);
#ifdef CROWD_INSTANCES
    if (drawInstances!=0) {
        world=(instanceTransform*vec4(position,1)).xyz;
        worldNormal=normalize(transpose(inverse(mat3(instanceTransform)))*vertexNormal);
        gl_Position=mvp*vec4(world,1);
    }
#ifdef CREATURE
    // Only the large-population test uses this program. Sample each
    // instance at its own position, including the shared-pose batches.
    float room;
    vertexSky=sampleSurfaceLight(normalize(vec3(0,1,0)+worldNormal*.53),true,room);
#endif
#endif
    if (chaosAura.y > 0.0) {
        float crest = waveAt(world);
        float width = mix(0.012, chaosAura.y, crest * crest);
        width *= 1.0 + 1.6 * armHeat(world);
        // Blur across the outline normal. Keep the kernel narrow at the
        // trough so the soft edge still hugs the actor.
        width += chaosAura.w * min(0.90 * width, 0.008 * gl_Position.w);
        gl_Position += mvp * vec4(vertexNormal * width, 0.0);
    }
}`

const fragmentShader = "#version 330\n" + surfaceFragment
const crowdSceneFragment = "#version 330\n#define CROWD_INSTANCES\n" + surfaceFragment
const surfaceFragment = screenDoor + `
#ifdef TERRAIN
const bool terrain=true;
#else
const bool terrain=false;
#endif
#ifdef CREATURE
const bool creature=true;
#ifdef CROWD_INSTANCES
in vec3 vertexSky;
#endif
#else
const bool creature=false;
#endif
const bool general=!(terrain || creature);
in vec2 uv;
in vec4 tint;
in vec3 world;
in vec3 liftWorld;
in vec3 vialLocal;
in vec3 worldNormal;
uniform sampler2D texture0;
uniform sampler2D texture1;
uniform sampler2D texture2; // material normal slot: relief slopes and metal mask
uniform sampler2D garmentMask; // fitted armor on an otherwise native Chaos atlas
uniform float enhancedMaterials;
uniform vec4 colDiffuse;
uniform float projectileFade;
uniform float cameraFade;
uniform vec4 decorSight; // axis + length, or center + negative radius for a guide portrait
uniform float stageBounce;
uniform float modern, shadowPass, receiveShadow;
uniform float modelNormals;
uniform vec3 surfaceState; // BM coverage, finish, cracked Chaos armour
uniform sampler2D actorShadow;
uniform sampler2D panelDepth;
uniform vec4 panels[8]; // placed glazing, in world space
uniform vec4 panelFrames[8]; // half-extents XY; Z selects the wall-facing basis
vec3 windowSpace(int id, vec3 v) {
#ifdef CEILING_ROOM
    return v;
#else
    return panelFrames[id].z>.5 ? v.xzy : v;
#endif
}
uniform vec3 eye, lampColor;
uniform float cloudCover;
uniform vec2 eventLight;
uniform vec4 lamp;
uniform vec4 weaponLights[3]; // fire and ribbon (position, power), then ribbon colour
uniform vec4 crystalLights[2];
uniform float healthLightCount;
uniform vec2 sceneryClock; // inverse torch cell width, elapsed level time
uniform vec4 healthLights[8]; // position and emission strength
const float auraBrightness = 0.94;
` + sunSpace + auraWave + `
out vec4 pixel;
mat2x3 surfaceFrame(vec3 n, vec3 baseWorld) {
    // Rebuild the UV frame from the posed triangle, including mirrored UVs.
    vec3 dx = dFdx(baseWorld), dy = dFdy(baseWorld);
    vec2 ux = dFdx(uv), uy = dFdy(uv);
    float orientation = sign(ux.x*uy.y-ux.y*uy.x);
    vec3 t = (dx*uy.y-dy*ux.y)*orientation;
    vec3 b = (dy*ux.x-dx*uy.x)*orientation;
    t -= n*dot(n,t);
    b -= n*dot(n,b);
    t *= inversesqrt(max(dot(t,t),1e-18));
    b *= inversesqrt(max(dot(b,b),1e-18));
    return mat2x3(t,b);
}

` + skyRadiance + arenaReliefShader + moltenSurfaceShader + lavaLightShader + smithFractures + shadowVisibilityAndLighting

// Shared material-space patterns for both the scene and crowd shaders.
const smithFractures = `
// A fractured layer below the polished face. The nearest two inclusions
// define a thin irregular sheet; transparent gaps leave the core visible.
vec2 iceInclusion(vec2 cell) {
    vec3 p = fract(cell.xyx * vec3(0.1031,0.1030,0.0973));
    p += dot(p,p.yzx+33.33);
    return fract((p.xx+p.yz)*p.zy);
}
vec3 iceInterior(vec2 p, float footprint) {
    vec2 cell = floor(p), local = fract(p);
    float first = 8.0, second = 8.0;
    vec2 seed = vec2(0.0);
    for (int y=-1; y<=1; y++) for (int x=-1; x<=1; x++) {
        vec2 offset = vec2(x,y);
        vec2 inclusion = iceInclusion(cell+offset);
        vec2 d = offset+0.15+0.70*inclusion-local;
        float dist2 = dot(d,d);
        if (dist2 < first) {
            second = first; first = dist2; seed = inclusion;
        } else second = min(second,dist2);
    }
    float gap = second-first;
    float width = max(0.038,footprint);
    float fracture = (1.0-smoothstep(0.0,width,gap)) * (0.038/width);
    // Discontinuous faces fade into a continuous cloudy core at long range.
    float resolve = 1.0-smoothstep(0.14,0.65,footprint);
    return vec3(fracture*resolve, (seed-0.5)*resolve);
}
// A tapered split with a short branching fissure. Compute the footprint
// before selecting a cell so a narrow lip fades smoothly at play distance.
vec2 plateFracture(vec2 coords) {
    vec2 cells = coords * vec2(3.0,4.0);
    float footprint = max(0.004, length(fwidth(cells))*0.52);
    vec2 seed = iceInclusion(floor(cells)+vec2(11.0,7.0));
    vec2 p = fract(cells)-0.5-(seed-0.5)*0.12;
    float angle = 6.28*seed.x;
    p = mat2(cos(angle),sin(angle),-sin(angle),cos(angle))*p;
    float run = 1.0-smoothstep(0.23,0.42,abs(p.x));
    float bend = 0.14*abs(p.x+0.21)-0.62*abs(p.x+0.09)
               + 0.91*abs(p.x-0.03)-0.72*abs(p.x-0.17);
    float gap = p.y-bend;
    float branch = gap-0.70*(p.x+0.09);
    float fork = smoothstep(-0.10,-0.06,p.x)*(1.0-smoothstep(0.03,0.15,p.x));
    float width = mix(0.007,0.018,seed.y)*run;
    float cut = max(1.0-smoothstep(width,width+footprint,abs(gap)),
                    fork*(1.0-smoothstep(width*0.42,width*0.42+footprint,abs(branch))));
    float lip = 1.0-smoothstep(0.003,0.008+footprint,abs(gap-width-0.009));
    return vec2(cut,lip)*run*(1.0-smoothstep(0.018,0.085,footprint));
}
`

// The full-resolution and shared paths evaluate the same shadow kernels.
const surfaceVisibilityGLSL = `float skyBlockage(vec3 face,int i,float covered) {
    vec4 region=sunRegions[i],tile=sunTiles[i];
    vec2 direction=tile.xy;
    // A shadow map looking at the far side of this face can contain the
    // receiver itself as the first hit. That is not a view into the room.
    float facing = dot(face,vec3(direction.x,1,direction.y));
    if (facing <= 0.0) return 1.0;
    ivec2 origin=tileOrigin(tile);
    int size=int(tile.w);
    vec2 projected = world.xz - world.y*direction;
    vec2 uv = (projected-region.xy)/region.z;
    if (any(lessThan(uv,vec2(0))) || any(greaterThanEqual(uv,vec2(1)))) return 0.0;
    vec2 cell=uv*size, p=cell-.5;
#if defined(TERRAIN) || defined(CREATURE)
    // Use a local bilinear footprint for creatures and silhouette edges.
    // The receiver cache, player and armour retain the 3x3 filter.
    const int first=0;
    ivec2 center=ivec2(floor(p));
    vec2 f=fract(p);
    vec2 wx=vec2(1.0-f.x,f.x),wy=vec2(1.0-f.y,f.y);
#else
    const int first=-1;
    vec2 f=fract(cell);
    ivec2 center=ivec2(floor(cell));
    // Quadratic weights shift continuously with the receiver, including
    // when a new row of depth samples enters the footprint.
    vec2 left=.5*(1.0-f)*(1.0-f), right=.5*f*f;
    vec2 middle=1.0-left-right;
    vec3 wx=vec3(left.x,middle.x,right.x), wy=vec3(left.y,middle.y,right.y);
#endif
    vec2 slope = -face.xz/max(facing,.04);
    float blocked = 0.0;
    float contactBlock = 0.0;
    for (int y=first; y<=1; y++) for (int x=first; x<=1; x++) {
        ivec2 tap = clamp(center+ivec2(x,y),ivec2(0),ivec2(size-1));
        vec3 layers=sunLayers(texelFetch(sceneryDepth,origin+tap,0));
        vec2 offset = (vec2(tap)-p)*(region.z/size);
        float receiver = world.y-region.w+dot(offset,slope);
        float weight = wx[x-first]*wy[y-first];
        if(max(layers.x,layers.y)>0.0) {
            blocked += weight*sunCover(layers,receiver,vec2(.035,.13));
            // At a closed corner a neighbour on the receiver plane must
            // not average away a blocker just centimetres in front of it.
            if(covered>0.0)
                contactBlock=max(contactBlock,sunCover(layers,receiver,vec2(.008,.025))*smoothstep(0.0,.12,weight));
        }
    }
    return mix(blocked,max(blocked,contactBlock),covered);
}

float scenerySunVisibility(vec3 face,float covered) {
    if(sunRegions[0].z<=0.0) return 1.0;
    float blocked=skyBlockage(face,0,covered);
    if(sunBlend>.001) blocked=mix(blocked,skyBlockage(face,1,covered),sunBlend);
    return 1.0-blocked;
}

vec3 sampleSurfaceLight(vec3 face, bool needsSun, out float enclosure) {
    vec3 receiver=world+face*min(.45,accessGrid.w*.22);
    float access=accessGrid.w>0.0 ? sampleAccess(receiver).r : 1.0;
    vec3 contact=world+.012*face;
    float opening=0.0;
    enclosure=0.0;
    if(accessGrid.w>0.0) {
        // Test the air on the visible side of the face, beyond the grid
        // cells intersecting the terrain. A sunlit cliff is not a room.
        vec3 airPoint=receiver+face*(2.0/length(face/accessSpacing));
        // Along a wall, move the probe below a potential ceiling edge.
        // Otherwise the vertical interpolation includes the roof exterior.
        airPoint.y-=accessSpacing.y*(1.0-smoothstep(0.0,.5,abs(face.y)));
        float skyOutside=sampleAccess(airPoint).r;
        enclosure=1.0-smoothstep(.18,.50,skyOutside);
        if(enclosure>0.0) {
            vec2 zenith=zenithVisibility(contact,face);
            // The roof itself is the first hit when looking up from its
            // underside. Equal depths there do not indicate an opening.
            opening=face.y < -.04 ? 0.0 : zenith.y;
            // Probes interpolated across the rock can belong to the open
            // air outside. Bound that fill with exposure on the room side.
            float roomAccess=min(access,skyOutside);
            access=mix(access,supportedSky(contact,face,roomAccess,zenith.x),enclosure);
        }
    }
    if(doorSun.z>.5) access*=doorSky(receiver);

    float staticShade=needsSun ? scenerySunVisibility(face,enclosure) : 1.0;
    if(needsSun && doorSun.z>.5) staticShade*=doorVisibility(receiver,0,doorSun.xy);
    float shaftSky=0.0;
    if(opening>0.0 && access<.65)
        shaftSky=opening*overheadLight(contact,face)*enclosure*(1.0-smoothstep(.12,.65,access));
    return vec3(staticShade,access,shaftSky);
}
`

const shadowVisibilityAndLighting = icefieldSkylight + skyAccessShader + torchShader + `
uniform vec2 receiverPixel;
uniform sampler2D receiverCache;
` + surfaceVisibilityGLSL + `
float visibility(vec3 face) {
    if (receiveShadow < 0.5) return 1.0;
    vec3 s = lightSpace(world)*0.5+0.5;
    if (any(lessThan(s,vec3(0.008))) || any(greaterThan(s,vec3(0.992)))) return 1.0;
    float blocked = 0.0;
    ivec2 size = textureSize(actorShadow,0);
    // Compare each tap to the depth of the *receiver plane* at that
    // texel. A tilted plate shouldn't cast a dotted shadow on itself.
    vec3 axis = shadowAxis(), side = shadowSide(axis);
    float facing = dot(face,axis);
    vec2 slope = 0.30*vec2(dot(face,side),dot(face,cross(axis,side)))
               / (facing < 0.0 ? min(-0.08,facing) : max(0.08,facing));
    for(int y=-1;y<=1;y++) for(int x=-1;x<=1;x++) {
        ivec2 tap = clamp(ivec2(s.xy*vec2(size)+vec2(x,y)*1.5),ivec2(0),size-1);
        vec2 stored = texelFetch(actorShadow,tap,0).rg;
        float depth = stored.r + stored.g/255.0;
        vec2 offset = (vec2(tap)+0.5)/vec2(size)-s.xy;
        blocked += smoothstep(0.00045,0.00165,s.z+dot(slope,offset)-depth);
    }
    return 1.0-blocked/9.0;
}

// Compare with the baked room depth along four nearby rays. Correct for
// receiver-plane tilt, especially on vertical panels and the sides of boxes.
float panelVisibility(int id, vec3 fromPanel, vec3 face) {
    float depth = -fromPanel.y;
    vec2 p = fromPanel.xz / (3.6*depth) + .5;
    int size = textureSize(panelDepth,0).y;
    float seen = 0.0;
    for (int y=-1; y<=1; y+=2) for (int x=-1; x<=1; x+=2) {
        ivec2 tap = clamp(ivec2(p*size + vec2(x,y)*1.4),ivec2(0),ivec2(size-1));
        vec2 along = ((vec2(tap)+.5)/float(size)-.5)*3.6;
        float denom = dot(face,vec3(along.x,-1,along.y));
        float receiver = depth;
        if (abs(denom)>.03) receiver = clamp(dot(face,fromPanel)/denom,depth-1.5,depth+1.5);
        float stored = texelFetch(panelDepth,ivec2(id*size+tap.x,tap.y),0).r*32.0;
        seen += 1.0-smoothstep(.12,.55,receiver-stored);
    }
    return .25*seen;
}

// Glass scatters some skylight even under cloud cover. W is the direct
// sunlight or moonlight that can still form a patch through the pane.
vec4 windowSky() {
    float day = smoothstep(-.16,.42,skyOrbit.y);
    float lowSun = day*(1.0-smoothstep(.06,.48,skyOrbit.y))*(1.0-cloudCover);
    vec3 diffuse = mix(vec3(.14,.25,.46),vec3(.82,.91,1.0),day);
    diffuse *= mix(vec3(1.0),vec3(1.08,.81,.62),lowSun)*(1.0-.36*cloudCover);
    float direct = smoothstep(.08,.63,abs(skyOrbit.y))*(1.0-.97*cloudCover)*mix(.24,1.0,day);
    return vec4(diffuse,direct);
}
vec3 windowKey() { return skyOrbit.y >= 0.0 ? skyOrbit.xyz : -skyOrbit.xyz; }
vec3 windowBeamColor() { return mix(vec3(.42,.65,1.0),vec3(1.25,1.13,.94),smoothstep(-.12,.12,skyOrbit.y)); }

// Project the reflected sightline into the downward view of this window.
// Correct once for viewing a pane away from the centre of the depth tile.
int nearestWindow() {
    int id=0;
    float nearest=1e12;
    for (int i=0;i<int(panelCount);i++) {
        vec3 d=world-panels[i].xyz;
        float dist=dot(d,d);
        if (dist<nearest) { nearest=dist; id=i; }
    }
    return id;
}
vec3 reflectedRoom(int id, vec3 ray, vec3 fallback) {
    ray=windowSpace(id,ray);
    vec2 slope=ray.xz/max(.03,-ray.y);
    vec2 at=.5+slope/3.6;
    float size=float(textureSize(panelDepth,0).y);
    vec2 tileScale=vec2(size/float(textureSize(panelDepth,0).x),1);
    vec2 tile=vec2(float(id),0);
    vec2 margin=vec2(.5/size);
    float depth=textureLod(panelDepth,(tile+clamp(at,margin,1.0-margin))*tileScale,0).r*32.0;
    at+=windowSpace(id,world-panels[id].xyz).xz/(3.6*max(.5,depth));
    float edge=max(abs(at.x-.5),abs(at.y-.5));
    vec4 hit=textureLod(panelDepth,(tile+clamp(at,margin,1.0-margin))*tileScale,0);
    float valid=(1.0-smoothstep(.44,.5,edge))*(1.0-smoothstep(.97,1.0,hit.r));
    return mix(fallback,hit.gba,valid);
}

vec3 roofGlass(vec3 paint) {
    // The side faces reuse the left metal strip of the original atlas.
    vec2 border=min(uv,1.0-uv);
    float glass=smoothstep(.32,.53,dot(paint,vec3(.21,.72,.07)))
               *step(.135,border.x)*step(.085,border.y);
    vec3 frame=.62*paint;
    int id=nearestWindow();
    vec3 underside=windowSpace(id,vec3(0,-1,0));
    mat2x3 axes=surfaceFrame(underside,world);
    if (glass<=0.0) return frame;

    // The 4 x 7 panes have slightly bowed centres and bevelled lips. Anchor
    // their normals to the glazing bars, including on rotated windows.
    vec2 cell=2.0*fract((uv-vec2(.13,.08))*vec2(4.0/.74,7.0/.84))-1.0;
    vec2 bevel=smoothstep(vec2(.62),vec2(.97),abs(cell));
    vec3 tilt=axes*(cell*(.015+.14*bevel));
    vec3 n=normalize(underside+tilt);
    vec3 sight=normalize(world-eye);
    float facing=clamp(dot(-sight,n),0.0,1.0);
    float fresnel=.075+.88*pow(1.0-facing,3.0);
    vec3 indoorTint=sqrt(windowSky().rgb);
    vec3 transmitted=paint*indoorTint;
    if (discs.x>0.0) {
        vec3 outside=skyColor(normalize(sight-.19*tilt),skyOrbit.xyz);
        transmitted=mix(outside*vec3(.92,.98,1.0),transmitted,.09);
    }
    vec3 reflected=reflectedRoom(id,reflect(sight,n),vec3(.24,.27,.28))*indoorTint;
    float lip=max(bevel.x,bevel.y);
    vec3 pane=mix(transmitted,reflected,fresnel);
    // Catch sky light on the lip facing the sun or moon, rather than
    // drawing an identical white outline around every piece of glass.
    pane+=lip*max(0.0,dot(tilt,windowKey())*5.0)*.26*indoorTint;
    return mix(frame,pane,glass);
}

// Clip the eye-to-surface segment to the inclined volume beneath each grille.
// Integrating only that segment keeps nearby silhouettes clear and prevents
// the light from looking like a translucent card that turns with the camera.
float panelShaft(int id, vec3 ray, float distanceToSurface) {
    vec4 panel = panels[id];
    vec3 key=windowSpace(id,windowKey());
    if (key.y<=.025) return 0.0;
    vec2 slope=key.xz/max(.15,key.y);
    ray=windowSpace(id,ray);
    vec3 shearedRay=ray;
    shearedRay.xz-=ray.y*slope;
    vec3 invRay=mix(vec3(-1),vec3(1),greaterThanEqual(shearedRay,vec3(0)))/max(abs(shearedRay),.00001);
    vec2 opening = panelFrames[id].xy;
    vec3 origin = windowSpace(id,eye-panel.xyz);
    const float reach = 16.0;
    vec3 halfBox = vec3(opening.x+1.8,reach*.5,opening.y+1.8);
    vec3 centred = origin+vec3(0,reach*.5,0);
    centred.xz -= origin.y*slope;
    vec3 a = (-halfBox-centred)*invRay, b = (halfBox-centred)*invRay;
    vec3 lo = min(a,b), hi = max(a,b);
    float entry = max(0.0,max(lo.x,max(lo.y,lo.z)));
    float exit = min(distanceToSurface,min(hi.x,min(hi.y,hi.z)));
    if (exit <= entry) return 0.0;
    float stepSize = (exit-entry)*.25, sum = 0.0;
    for (int j=0; j<4; j++) {
        vec3 p = origin + ray*(entry+(float(j)+.5)*stepSize);
        float depth = -p.y;
        vec2 across = abs(p.xz-p.y*slope)/(opening+.11*depth);
        float edge = max(across.x,across.y);
        float density = (1.0-smoothstep(.40,1.0,edge))*(1.0-smoothstep(1.0,reach,depth));
        // Close to the glass the opening is an area source; farther down,
        // the fixture's depth tile keeps the shaft out of platforms below.
        if (depth > 2.0 && density > 0.0) {
            vec2 uv = clamp(.5+p.xz/(3.6*depth),vec2(.005),vec2(.995));
            int size = textureSize(panelDepth,0).y;
            float blocker = texelFetch(panelDepth,ivec2(uv*size)+ivec2(id*size,0),0).r*32.0;
            density *= 1.0-smoothstep(blocker,blocker+.65,depth);
        }
        sum += density;
    }
    return sum*stepSize;
}

// Small ice facets anchored to the snow. Fade out as soon as the camera
// can no longer resolve them, rather than sparkling across distant slopes.
float snowFacet(vec3 p, vec3 normal, out vec3 facetNormal) {
    // Slice compact grains in world space. A 2D projection can collapse
    // to one dimension on a steep face and turn a glint into a long line.
    // Tilt the lattice so flat floors don't all slice the same cell height.
    vec3 grid = reflect(p,vec3(1,2,2)/3.0)*9.0;
    float footprint = max(length(dFdx(grid)),length(dFdy(grid)));
    float resolved = 1.0-smoothstep(.18,.50,footprint);
    vec3 index = floor(grid);
    vec2 cell = index.xy+index.z*vec2(.73,1.37);
    vec3 offset = vec3(grainSeed(cell),grainSeed(cell+17.0),grainSeed(cell-11.0));
    float distanceToCenter = length(fract(grid)-(.28+.44*offset));
    vec3 tilt = vec3(grainSeed(cell+3.1),grainSeed(cell+9.7),grainSeed(cell-5.1))-.5;
    facetNormal = normalize(normal+1.65*(tilt-normal*dot(tilt,normal)));
    float edge = clamp(.5*footprint,.012,.065);
    return resolved*(1.0-smoothstep(.21-edge,.21+edge,distanceToCenter));
}

float iceGlint(vec3 facet, vec3 view, vec3 source) {
    vec3 h = view+source;
    h *= inversesqrt(max(dot(h,h),.0001));
    float align = max(dot(facet,h),0.0);
    float fresnel = .018+.982*pow(1.0-clamp(dot(view,h),0.0,1.0),5.0);
    // A little roughness widens the reflection around the sharp facet.
    return max(dot(facet,source),0.0)*smoothstep(0.0,.12,dot(facet,view))
         * fresnel*(8.0*pow(align,14.0)+84.0*pow(align,90.0));
}

void localSpill(vec4 source, float range2, vec3 color, vec3 n, vec3 v, float glossPower,
                 inout vec3 light, inout vec3 spec) {
    if (source.w <= 0.0) return;
    vec3 delta = source.xyz-world;
    float d2 = dot(delta,delta);
    if (d2 >= range2) return;
    vec3 dir = delta*inversesqrt(max(.0001,d2));
    float facing = max(dot(n,dir),0.0);
    float fade = 1.0-d2/range2;
    vec3 incident = color*(source.w*fade*fade/(.8+d2));
    light += incident*(.07+.93*facing);
    if (glossPower > 0.0 && facing > 0.0) {
        vec3 h = dir+v;
        h *= inversesqrt(max(.0001,dot(h,h)));
        spec += incident*facing*pow(max(dot(n,h),0.0),glossPower);
    }
}
void nearbyLighting(vec3 n, vec3 v, float power, inout vec3 light, inout vec3 spec) {
    localSpill(weaponLights[0],12.25,vec3(1,.34,.075),n,v,power,light,spec);
    localSpill(weaponLights[1],12.25,weaponLights[2].rgb,n,v,power,light,spec);
    if (crystalLights[0].w > 0.0) {
        const vec3 crystalColor = vec3(.19,.44,1.0);
        localSpill(crystalLights[0],49.0,crystalColor,n,v,power,light,spec);
        localSpill(crystalLights[1],49.0,crystalColor,n,v,power,light,spec);
    }
}

void shadeSurface() {
#ifndef SOLID_BRUSH
    if (modern>.5 && panelCount>.5 && surfaceState.y==-20.0) discard;
    if (general && skyOrbit.w>.5 && surfaceState.y==-11.0) discard;
#endif
    vec3 daylight=vec3(1.0);
    if (skyOrbit.w>.5) {
        float day=smoothstep(-.19,.37,skyOrbit.y);
        float dusk=1.0-smoothstep(.01,.37,abs(skyOrbit.y));
        daylight=mix(vec3(.21,.31,.51),vec3(1.0),day)*mix(vec3(1),vec3(1.12,.74,.57),dusk);
        float gold=eventLight.x*smoothstep(-.12,.10,skyOrbit.y)*(1.0-smoothstep(.32,.70,skyOrbit.y));
        daylight*=mix(vec3(1),vec3(1.12,.94,.77),gold);
        daylight+=eventLight.y*(1.0-day)*(1.0-.7*cloudCover)*vec3(.05,.065,.08);
    }
#if !defined(SOLID_BRUSH) && !(defined(CREATURE) && defined(CROWD_INSTANCES))
#ifdef CROWD_INSTANCES
    // The stress camera orbits independently. It never compresses its
    // boom or fades actors, but opaque props can still cover the player.
    float fade = 0.0;
#else
    float fade = terrain ? 0.0 : cameraFade;
#endif
    if (decorSight.w < 0.0 && surfaceState.x <= 1.0 && distance(world.xz,decorSight.xz) < -decorSight.w) discard;
    if (decorSight.w>0.0 && surfaceState.x<=1.0) {
        vec3 ray=world-eye;
        float along=dot(ray,decorSight.xyz);
        float across=length(ray-along*decorSight.xyz);
        float radius=.38+.155*max(0.0,along);
        fade=(1.0-smoothstep(.76*radius,1.16*radius,across))
            *(1.0-smoothstep(decorSight.w+.18,decorSight.w+.60,along));
    }
    if (fade > 0.0) {
        if (coveredByFade(fade)) discard;
    }
#endif
    pixel = texture(texture0, uv);
    vec3 arenaSlope = vec3(0.0);
    float ambientVisibility = 1.0, keyVisibility = 1.0;
    int reliefPanel = -1;
    bool healthVial = general && surfaceState.y == -14.0;
    bool luminousIce = general && surfaceState.y==-5.0 && surfaceState.z<=-4.0;
#ifdef OPAQUE_FIGHTER
    const bool arenaEnhanced=false;
#else
    bool arenaEnhanced = !creature && (terrain || surfaceState.y < 0.0) && !healthVial && modern > 0.5 && enhancedMaterials > 0.5;
#endif
    bool arenaPhysical = arenaEnhanced && (terrain || surfaceState.y >= -10.0);
    vec4 response = vec4(0.0);
    if (arenaPhysical) {
        response = arenaFinishResponse[int(-surfaceState.y)-1];
        if (shadowPass < 0.5 && arenaReliefMode > 0.5)
            sampleArenaRelief(pixel, response, arenaSlope, ambientVisibility, keyVisibility, reliefPanel);
    }
    pixel = pixel * colDiffuse * tint;
    float bmAlpha = surfaceState.x;
    // BM Base, BaseTransparent and Add have distinct coverage rules.
    // Apply those rules before both the colour and shadow-depth passes.
    if (bmAlpha == 1.0) pixel.a = colDiffuse.a*tint.a;
#ifndef SOLID_BRUSH
    if (bmAlpha == 2.0) {
        if (pixel.a < 0.5) discard;
        pixel.a = 1.0;
    }
    if (pixel.a < 0.01) discard;
#endif
#if !defined(TERRAIN) && !defined(CREATURE)
    pixel.a *= 1.0 - projectileFade;
#ifndef OPAQUE_FIGHTER
    if (shadowPass > 0.5) {
        if (bmAlpha >= 3.0) discard;
        if (pixel.a < 0.35) discard;
        float d = gl_FragCoord.z*255.0;
        pixel = vec4(floor(d)/255.0,fract(d),0,1);
        return;
    }
    if (chaosAura.y > 0.0) {
        float crest = waveAt(world);
        float facing = abs(dot(worldNormal, normalize(eye-world)));
        float inner = smoothstep(0.0,0.55,facing);
        vec3 color = chaosTint.rgb * mix(0.68,1.0,inner);
        float opacity = pixel.a * auraStrength * auraBrightness * mix(.26,.59,inner) * mix(.68,1.0,crest);
        pixel = vec4(color, 1.0 - pow(1.0 - opacity, chaosAura.x));
        return;
    }
    if (surfaceState.y == -18.0) {
        vec3 n = normalize(cross(dFdx(world),dFdy(world)));
        vec3 v = normalize(eye-world);
        float rim = pow(1.0-clamp(abs(dot(n,v)),0.0,1.0),2.4);
        vec3 reflection = reflect(-v,n);
        float flash = pow(max(dot(reflection,outsideKey()),0.0),30.0);
        float cut = .5+.5*dot(n,normalize(vec3(-.42,.68,.52)));
        // The original painted inclusions remain visible beneath the clear
        // outer cut; grazing facets reflect more sky and transmit less core.
        vec3 mineral = pixel.rgb*vec3(.62,.69,.90);
        if (bmAlpha < 3.0) {
            // Offset the buried inclusions in the local UV frame. Turning
            // the gem moves the interior more slowly than the surface cut.
            vec2 through = transpose(surfaceFrame(n,world))*refract(-v,n,.68);
            vec3 inclusion = texture(texture0,uv+.038*through).rgb;
            mineral = mix(mineral,inclusion*vec3(.38,.40,.72),.42);
            // Light from within follows the painted inclusions. Keep dark
            // seams between the blue body and its brightest icy flecks.
            float vein = smoothstep(.26,.90,dot(inclusion,vec3(.20,.55,.25)));
            mineral += mix(vec3(.015,.055,.24),vec3(.28,.40,.58),vein*vein*vein);
        } else {
            pixel.a *= .48+.52*rim;
        }
        pixel.rgb = mineral*(.48+.58*cut) + vec3(.045,.065,.15)
                  + vec3(.36,.61,.88)*rim + flash*vec3(.90,.94,1.0);
        return;
    }
    if (arenaEnhanced && (surfaceState.y == -15.0 || surfaceState.y == -16.0)) {
        pixel.rgb = moltenSurface(pixel.rgb,world,sceneryClock.y,surfaceState.y == -16.0);
        return;
    }
    if (arenaEnhanced && surfaceState.y == -17.0) {
        float vein=smoothstep(.48,.80,pixel.r)*smoothstep(.24,.55,pixel.g)
                  *smoothstep(.30,.56,pixel.r-pixel.b);
        float pulse=sin(dot(world.xz,vec2(1.7,.84))-.72*sceneryClock.y);
        pixel.rgb+=vein*pulse*vec3(.019,.065,.027);
    }
#endif
    if (surfaceState.z > 0.0) {
        // The original material map keeps skin, straps and cloth intact,
        // including when a custom PNG repaints a rigid plate another colour.
        float polish = texture(texture1,uv).a;
        vec2 damage = plateFracture(uv)*smoothstep(0.30,0.36,polish);
        if (surfaceState.z > 1.5) damage *= texture(garmentMask,uv).r;
        pixel.rgb = pixel.rgb*(1.0-0.79*damage.x) + damage.y*(0.06+0.20*pixel.rgb);
    }
#endif
    // Treat the aura as an extended light around the posed character. The
    // costume receives light from every side; nearby surfaces receive spill
    // according to their distance and orientation toward the character.
    vec3 reflected = vec3(0.0);
    if (chaosSource.w > 0.0) {
        vec3 offset = world - chaosSource.xyz;
        offset.y -= clamp(offset.y, 0.22*chaosSource.w, 0.84*chaosSource.w);
        float dist2 = dot(offset,offset);
        float relativeDist2 = dist2/(chaosSource.w*chaosSource.w);
        float reach = max(0.0,1.0-relativeDist2/2.6);
        vec3 normal = normalize(cross(dFdx(world),dFdy(world)));
        if (dot(worldNormal,worldNormal) > 1e-8) normal = normalize(worldNormal);
        float toward = max(0.0, dot(normal,-offset*inversesqrt(max(dist2,1e-6))));
        float energy = 1.45*reach*reach*(0.07+toward)/(1.0+1.6*relativeDist2);
        if (general && chaosAura.x > 0.0) {
            float edge = 1.0 - clamp(abs(dot(normal,normalize(eye-world))),0.0,1.0);
            energy = (0.58 + 0.60*waveAt(world)) * (0.86 + 0.76*edge*edge);
            if (chaosTint.w > 0.0) energy *= mix(0.32,1.35,armHeat(world));
        }
        vec3 albedo = pixel.rgb * pixel.rgb;
        float sheen = 0.055 * dot(pixel.rgb,vec3(0.21,0.72,0.07));
        // Share the light budget across channels: the archer's white aura
        // should reveal her gold trim rather than blowing out her armor.
        vec3 spectrum = chaosTint.rgb * chaosTint.rgb;
        reflected = auraStrength * auraBrightness * energy * 1.55 * spectrum / max(dot(spectrum,vec3(1)),0.001) * (albedo + sheen);
    }
    // The Frozen BM surfaces carry authored emission. Preserve their exact
    // unlit look in classic mode; in enhanced mode layer light over that base.
    bool luminous = surfaceState.y == 6.0;
    if (modern > .5 && panelCount > .5 && surfaceState.y == -19.0) {
        pixel.rgb = roofGlass(pixel.rgb);
        return;
    }
    bool arenaUnlit = (arenaEnhanced && !arenaPhysical) || (!arenaEnhanced && surfaceState.z<0.0 && (int(-surfaceState.z) & 2)!=0);
    bool unlit = arenaUnlit || surfaceState.y == 1.0 || (luminous && (enhancedMaterials < 0.5 || modern < 0.5)) || bmAlpha == 5.0;
    vec3 face = normalize(cross(dFdx(world), dFdy(world)));
    vec3 n = face;
    if (modelNormals > 0.5 && dot(worldNormal,worldNormal) > 1e-8)
        n = (gl_FrontFacing ? 1.0 : -1.0) * normalize(worldNormal);
    if (unlit || modern < 0.5) {
        bool nearbyLit = (weaponLights[0].w > 0.0 || weaponLights[1].w > 0.0 || crystalLights[0].w > 0.0)
                      && surfaceState.y > -11.0 && bmAlpha != 5.0;
        if (nearbyLit) {
            vec3 spill = vec3(0), unusedSpec = vec3(0);
            nearbyLighting(n,vec3(0),0.0,spill,unusedSpec);
            reflected += pixel.rgb*pixel.rgb*spill;
        }
        if (!unlit) {
            vec3 emission = healthVial ? pixel.rgb*pixel.rgb*uv.x : vec3(0);
            pixel.rgb *= 0.45 + 0.55*max(dot(n,normalize(vec3(-0.4,0.8,0.5))),0.0);
            pixel.rgb *= sqrt(daylight);
            if (healthVial) pixel.rgb = sqrt(pixel.rgb*pixel.rgb + emission);
        }
        if (nearbyLit || chaosSource.w > 0.0) pixel.rgb = sqrt(pixel.rgb*pixel.rgb + reflected);
        return;
    }
    if (general && modelNormals > 0.5 && enhancedMaterials > 1.5 && surfaceState.y >= 4.0) {
        vec3 base = world-liftWorld;
        // Shade the continuous bevel, not the facets of its tessellation.
        // Take the gradient on the undisplaced surface in world units.
        vec4 field = texture(texture1,uv);
        // Anchor positions at UV seams, but retain each plate's bevel normal
        // there: both faces can meet at a sharp, continuous edge.
        vec2 gradient = (field.gb-vec2(128.0/255.0)) * (0.5*0.018) * vec2(textureSize(texture1,0));
        vec3 dx = dFdx(base), dy = dFdy(base);
        vec3 tx = cross(dy,n), ty = cross(n,dx);
        float det = dot(dx,tx);
        if (abs(det) > 1e-12) {
            vec3 slope = (tx*dot(gradient,dFdx(uv)) + ty*dot(gradient,dFdy(uv))) / det;
            n = normalize(n - slope/max(1.0,length(slope)*0.52));
        }
    }
    vec3 v = normalize(eye-world);
    if (dot(arenaSlope,arenaSlope) > 0.0)
        n = normalize(n - arenaSlope + n*dot(n,arenaSlope));
    bool detailed = general && enhancedMaterials > 0.5 && surfaceState.y >= 2.0;
    float metal = 0.0, cavity = 1.0, polish = 0.0, iceMask = 0.0;
    mat2x3 frame;
    if (detailed) {
        vec4 detail = texture(texture2, uv);
        metal = detail.b;
        cavity = detail.a;
        if (luminous) iceMask = 1.0-smoothstep(0.07,0.61,cavity);
        polish = texture(texture1,uv).a;
        frame = surfaceFrame(n, world-liftWorld);
        n = normalize(n + frame*((detail.rg*255.0-128.0)/127.0 * (0.95*mix(0.18,0.90,max(metal,0.60*polish)))));
    }
    bool indoors = panelCount > .5 && accessGrid.w == 0.0;

    vec3 key=outsideKey();
    float sunFacing=smoothstep(0.0,.08,dot(face,key));
    bool needsSun=!indoors && sunFacing>0.0 && (dot(n,key)>0.0 || detailed);
    float actorVisibility = panelCastsShadow() || needsSun ? visibility(face) : 1.0;
#ifdef CEILING_ROOM
    const float shelter=0.0,skylight=0.0,staticShade=1.0,access=1.0,shaftSky=0.0,enclosure=0.0;
#else
    float shelter=0.0, skylight=0.0;
    if(iceHall>.5) shelter=hallShelter(world);
    vec4 cached=vec4(0.0);
    if(!creature && receiverPixel.x>0.0 && surfaceState.y<0.0)
        cached=textureLod(receiverCache,gl_FragCoord.xy*receiverPixel,0.0);
    // Perspective-correct reciprocal depth is linear across a triangle.
    // An edge or an actor in front of the map must sample its own shadow.
    vec3 shades;
    float enclosure=0.0;
#if defined(CREATURE) && defined(CROWD_INSTANCES)
    // Interpolate the sky on exposed surfaces, even on a large body.
    // Refine shadow edges, roofs and moving doors at full resolution.
    shades=vertexSky;
    float edge=abs(shades.r-.5);
    if (doorSun.z>.5 || shades.g<.50 || edge<.46) {
        vec3 fine=sampleSurfaceLight(face,needsSun,enclosure);
        float weight=max(1.-smoothstep(.36,.50,shades.g),step(.5,doorSun.z));
        weight=max(weight,1.-smoothstep(.40,.46,edge));
        shades=mix(vertexSky,fine,weight);
    }
#else
    if (abs(cached.w-gl_FragCoord.w) < gl_FragCoord.w*.001)
        shades=cached.rgb;
    else
        shades=sampleSurfaceLight(face,needsSun,enclosure);
#endif
    float staticShade=shades.r,access=shades.g,shaftSky=shades.b*(1.0-shelter);
    if(shelter>0.0) {
        float open=throughSkylight(world,key,.18+.020*max(0.0,24.0-world.y));
        // At noon the baked map also includes props; at other angles use
        // the actual moving aperture rather than leaving a noon-shaped mask.
        float localShade=mix(1.0,staticShade,smoothstep(.98,.999,dot(key,sun)));
        staticShade=mix(staticShade,open*localShade,shelter);
        vec3 toOpening=vec3(clamp(world.x,-12.,12.),30.,clamp(world.z,-4.,4.))-world;
        float dist=max(length(toOpening),.1);
        vec3 skyRay=toOpening/dist;
        skylight=(.22+.78*max(dot(n,skyRay),0.0))*max(skyRay.y,0.0)*170.0/(100.0+dist*dist);
        if(world.y<8.) skylight*=smoothstep(5.,9.,abs(world.z));
    }
#endif
    float direct=skyOrbit.w>.5 ? smoothstep(.015,.36,abs(skyOrbit.y)) : 1.0;
    direct*=1.0-.76*smoothstep(.36,.98,cloudCover);
    float sunVisibility = panelCastsShadow() ? 1.0 : actorVisibility;
    float exposed = indoors ? 0.0 : sunFacing*sunVisibility*(reliefPanel < 0 ? keyVisibility : 1.0)*staticShade*direct;
    float lit = max(dot(n,key),0.0)*exposed;
    // A warm key shapes the broad planes; a softer, cool sky from the
    // opposite side keeps shaded faces and landing surfaces readable.
    const vec3 skyDir = normalize(vec3(0.78,0.42,0.50));
    vec3 ambient = mix(vec3(0.18,0.13,0.10),vec3(0.38,0.48,0.64),n.y*0.5+0.5);
    vec4 glazing = panelCount > .5 ? windowSky() : vec4(0);
    if (indoors) ambient = glazing.rgb*mix(vec3(.21,.17,.15),vec3(.32,.29,.26),.5+.5*n.y);
    vec3 light = ambientVisibility*ambient + lit*vec3(2.10,1.66,1.19);
    vec3 shelteredFill=vec3(0);
    if (!indoors) {
        shelteredFill=(1.0-access)*mix(vec3(.042,.038,.036),vec3(.092,.085,.079),.5+.5*n.y);
        // The enclosed campaign floors have little or no sky. Diffuse
        // bounce separates steps from walls. A wider cool reflection on
        // equipment keeps the pose legible against similarly dark stone.
        float chamber=stageBounce*(1.0-smoothstep(.02,.52,access));
        vec3 indirect=mix(vec3(.034,.028,.023),vec3(.108,.120,.142),.5+.5*n.y);
        if (!terrain && surfaceState.y>=0.0 && !healthVial) {
            float edge=1.0-clamp(dot(n,v),0.0,1.0);
            indirect+=(.55+.7*max(n.y,0.0)+edge*edge)*vec3(.115,.135,.17);
        }
        shelteredFill+=chamber*indirect;
        // Mammoth's ice reflects some of the seam light back into the cavern.
        shelteredFill+=(1.0-access)*cavernIce*mix(.55,1.0,.5+.5*face.y)*vec3(.14,.16,.17);
        ambient=shelteredFill+access*ambient;
        ambient+=shaftSky*(.14+.86*max(n.y,0.0))*vec3(.39,.48,.61);
        light=ambientVisibility*ambient +lit*vec3(2.10,1.66,1.19)
             +access*ambientVisibility*max(dot(n,skyDir),0.0)*vec3(.29,.42,.61);
    }
    if(shelter>0.0) {
        vec3 bounce=mix(vec3(.14,.13,.12),vec3(.28,.255,.22),.5+.5*n.y);
        vec3 room=ambientVisibility*(bounce+skylight*vec3(.64,.72,.82))+lit*vec3(2.48,2.13,1.64);
        light=mix(light,room,shelter);
        ambient=mix(ambient,bounce,shelter);
    }
    light *= daylight;
    // Only illumination received from outside follows the solar clock.
    // Keep a small, stable indirect term deep under opaque stone.
    light+=ambientVisibility*shelteredFill*(1.0-shelter)*(1.0-daylight);
    vec3 delta = lamp.xyz-world;
    float dist2 = max(dot(delta,delta),0.0001);
    vec3 l = delta*inversesqrt(dist2);
    float local = lamp.w/(1.0+3.0*dist2);
    light += lampColor*local*(0.18+max(dot(n,l),0.0));
    float gloss = dot(pixel.rgb,vec3(0.21,0.72,0.07));
    float power = detailed ? mix(6.0,76.0,polish*polish) : 26.0;
    if (arenaPhysical) power = response.w;
    if (healthVial) power = mix(18.0,78.0,uv.y);
    vec3 spec = vec3(1.0,0.90,0.75)*lit*pow(max(dot(n,normalize(key+v)),0.0),power);
    spec *= daylight;
    spec += lampColor*local*pow(max(dot(n,normalize(l+v)),0.0),0.69*power);
    nearbyLighting(n,v,power,light,spec);
    float seamGlow=torchLighting(n,face,v,power,light,spec);
    if (general) light+=lavaIrradiance(world,n);
    for (int i=0; i<int(healthLightCount); i++) {
        vec3 offset = healthLights[i].xyz-world;
        float d2 = dot(offset,offset);
        if (d2 >= 4.0) continue;
        vec3 dir = offset*inversesqrt(max(.0001,d2));
        float falloff = 1.0-smoothstep(.16,4.0,d2);
        vec3 incident = vec3(.16,1.85,.46)*healthLights[i].w*falloff/(.42+d2);
        float cosine = max(0.0,dot(n,dir));
        light += incident*cosine;
        spec += incident*cosine*pow(max(0.0,dot(n,normalize(dir+v))),power);
    }
    float panelBounce = 0.0;
    for (int i=0; i<int(panelCount); i++) {
        vec3 worldDelta = panels[i].xyz-world;
        vec3 toPanel = windowSpace(i,worldDelta);
        float radius = abs(panels[i].w);
        // Indirect light reaches the ceiling beside the grille as well as
        // the room below. Keep that fill local in maps with an outdoor sky.
        if (!indoors && toPanel.y >= -.5)
            panelBounce = max(panelBounce,1.0-smoothstep(2.0*radius,6.0*radius,length(toPanel)));
        if (toPanel.y <= .03) continue;
        // Beyond both falloffs the diffuse cone and the directed
        // beam contribute zero. Keep indirect fill above this test.
        vec2 hor=abs(toPanel.xz);
        if (max(hor.x,hor.y) >= max(1.8*toPanel.y,1.48*(toPanel.y+.55*radius))) continue;
        float cone = 1.0-smoothstep(.38,1.48,length(toPanel.xz)/(toPanel.y+.55*radius));
        vec3 localKey=windowSpace(i,windowKey());
        vec2 atGlass = -toPanel.xz+toPanel.y*localKey.xz/max(.15,localKey.y);
        vec2 extent=panelFrames[i].xy;
        vec2 edge = abs(atGlass)-extent;
        float softEdge = .22+.10*toPanel.y;
        float beam = glazing.w*smoothstep(.025,.15,localKey.y)*(1.0-smoothstep(-softEdge,softEdge,max(edge.x,edge.y)));
        // Stay inside the panel depth tile so a grazing ray cannot light
        // a room for which the window has no visibility information.
        float spread = max(abs(toPanel.x),abs(toPanel.z))/toPanel.y;
        beam *= 1.0-smoothstep(1.55,1.8,spread);
        if (cone<=0.0 && beam<=0.0) continue;
        if (dot(n,worldDelta)<=0.0 && (beam<=0.0 || dot(n,windowKey())<=0.0)) continue;
        float d2 = dot(toPanel,toPanel);
        vec3 dir = worldDelta*inversesqrt(d2);
        float area=extent.x*extent.y;
        float energy = cone*toPanel.y*inversesqrt(d2)*(290.0/8.75)*area/(d2+(6.0/1.4)*area);
        float visible = panelVisibility(i,-toPanel,windowSpace(i,face));
        if (i==reliefPanel) visible *= keyVisibility;
        if (i==int(panelKey.w)) visible *= actorVisibility;
        vec3 incident = visible*energy*glazing.rgb;
        float cosine = max(dot(n,dir),0.0);
        light += incident*cosine;
        spec += incident*cosine*pow(max(dot(n,normalize(dir+v)),0.0),power);
        if (beam>0.0) {
            vec3 solar = visible*beam*max(dot(n,windowKey()),0.0)*windowBeamColor();
            light += solar;
            spec += solar*pow(max(dot(n,normalize(windowKey()+v)),0.0),power);
        }
    }
    light += glazing.rgb*enclosure*panelBounce*ambientVisibility*mix(vec3(.21,.17,.15),vec3(.32,.29,.26),.5+.5*n.y);
    float rim = pow(1.0-max(dot(n,v),0.0),3.0)*max(n.y*0.5+0.5,0.0);
    vec3 radiance = pixel.rgb*pixel.rgb*light + gloss*(0.15*spec + rim*vec3(0.024,0.038,0.056));
    if (!arenaPhysical && surfaceState.y==-5.0 && !luminousIce)
        radiance+=seamGlow*(.20+.67*gloss)*vec3(.15,.52,.84);
    if (healthVial) {
        // A dark meniscus and a luminous line below it give the green windows
        // depth without a second transparent shell or draw-order issues.
        float emission = uv.x;
        if (uv.x > .25 && uv.x < .5) {
            float height = vialLocal.y;
            float liquid = 1.0-smoothstep(.453,.461,height);
            float edge = min(abs(vialLocal.x),abs(vialLocal.z))/.175;
            float path = smoothstep(.05,.85,edge);
            float meniscus = exp(-145.0*abs(height-.455+.010*path));
            radiance *= mix(vec3(.50,.55,.64),vec3(.62,1.12,.80),liquid);
            emission *= .32+liquid*(.36+.95*path);
            radiance += vec3(.044,.41,.13)*meniscus;
        } else if (uv.x > .55 && uv.x < .90) {
            // The blessing's emerald facets surround a tilted inner seam.
            // Shift its apparent depth as the crystal turns past the eye.
            float facing = max(0.0,dot(n,v));
            float seam = dot(vialLocal,vec3(.72,1.0,-.34))-.025*facing;
            float heart = exp(-20.0*abs(seam));
            float glint = exp(-170.0*abs(seam-.015));
            radiance *= mix(vec3(.36,.42,.61),vec3(.64,.92,.77),heart);
            emission *= .22+.55*heart;
            radiance += heart*vec3(.015,.18,.09) + glint*vec3(.23,.53,.34);
        }
        vec3 reflectedRay = reflect(-v,n);
        float horizon = smoothstep(-.28,.35,reflectedRay.y);
        vec3 environment = ambient*daylight*mix(.12,.86,horizon);
        float fresnel = pow(1.0-max(0.0,dot(n,v)),3.0);
        radiance += emission*pixel.rgb*pixel.rgb + uv.y*(.28*spec+(.08+.72*fresnel)*environment);
    }
    if (arenaPhysical) {
        radiance = pixel.rgb*pixel.rgb*light + response.z*(.12+.65*gloss)*spec;
        // Metal takes a tinted reflection; ice keeps the cool sky highlight.
        if (surfaceState.y == -4.0 || surfaceState.y == -5.0) {
            vec3 coating = surfaceState.y == -4.0 ? pixel.rgb : vec3(.65,.84,1.0);
            float sky = smoothstep(-.15,.65,reflect(-v,n).y);
            float skyReflection=indoors ? .18 : mix(mix(.16,1.0,access),.18+.5*skylight,shelter);
            radiance += daylight*coating*(.03+.22*rim)*sky*ambientVisibility*skyReflection;
            if (general && surfaceState.y == -5.0 && cavernIce>.5) {
                // The Frozen armour's refracted inclusions, in the cavern's
                // own UV frame. Frost scatters the local light; clear ice
                // retains the painted backing and narrow reflections.
                mat2x3 iceFrame=surfaceFrame(n,world);
                vec2 through=transpose(iceFrame)*refract(-v,n,1.0/1.31);
                vec2 cells=uv*vec2(6.5,9.0);
                vec3 interior=iceInterior(cells+.52*through,length(fwidth(cells)));
                float frost=smoothstep(.36,.88,gloss+.26*interior.y);
                vec3 transmission=exp(-vec3(2.25,.82,.36)*(.38+.20*interior.y));
                vec3 core=pixel.rgb*pixel.rgb*transmission+.16*interior.x*vec3(.54,.82,1);
                core=mix(core,pixel.rgb*vec3(.58,.78,.86),.55*frost);
                radiance=mix(radiance,core*light+.36*spec,.54);
                // Broad scatter within the ice lifts the shaded floor and
                // pillars without amplifying every fine surface fracture.
                radiance+=(1.0-access)*ambientVisibility*vec3(.026,.037,.045);
                if (!luminousIce) radiance+=seamGlow*vec3(.15,.52,.84)*(.2+.67*gloss+.28*interior.x);
            }
        }
    }
    if (detailed) {
        // Broad reflection of the sky/ground boundary describes the round
        // plates even away from the sun; narrow glints pick out their rims.
        vec3 r = reflect(-v,n);
        float sky = smoothstep(-0.12,0.26,r.y);
        vec3 environment = mix(vec3(0.065,0.044,0.032),vec3(0.46,0.64,0.94),sky);
        // Large warm and cool sources remain visible across a plate at
        // play distance, where a tiny specular highlight is sub-pixel.
        environment += vec3(2.90,2.16,1.36)*smoothstep(0.60,0.93,dot(r,key))*exposed;
        environment += vec3(0.88,1.30,1.95)*smoothstep(0.52,0.92,dot(r,skyDir));
        environment=mix(ambient*.42,environment,access);
        if (indoors) environment = ambient*.36;
        environment=mix(environment,ambient*.48+skylight*vec3(.26,.31,.40),shelter);
        environment *= daylight;
        environment+=(1.0-shelter)*(.42*shelteredFill*(1.0-daylight)+shaftSky*sky*vec3(.18,.22,.28)*daylight);
        float fresnel = pow(1.0-clamp(dot(n,v),0.0,1.0),3.0);
        vec3 alloy = mix(pixel.rgb*pixel.rgb,pixel.rgb,0.72);
        radiance = pixel.rgb*pixel.rgb*light*(1.0-0.44*metal)*cavity;
        const float metalReflectionStrength = 0.78;
        radiance += metalReflectionStrength*metal*alloy*cavity*(environment*(0.66+0.68*fresnel) + spec*0.90);
        // Dielectric highlights take the light colour (not the albedo).
        // Plush is nearly diffuse; antler and bone have a soft satin lobe;
        // ice and cut beryl catch narrow glints and a grazing sky reflection.
        radiance += (1.0-metal)*polish*polish*(0.32*spec + 0.14*fresnel*environment);
        radiance *= 0.88; // Lower smith material exposure without changing bevel normals.
        if (luminous) {
            radiance = mix(radiance,pixel.rgb*pixel.rgb,0.58);
            vec2 cells = uv * vec2(11.0,17.0);
            vec2 uvDx = dFdx(uv), uvDy = dFdy(uv);
            float footprint = length(fwidth(cells));
            if (iceMask > 0.0) {
                // Apparent depth is in atlas space, fixed to the animated
                // armour. Only buried features shift when the eye moves.
                vec2 through = transpose(frame) * refract(-v,n,1.0/1.31);
                vec3 interior = iceInterior(cells + 0.62*through, footprint);
                vec3 deep = iceInterior(0.53*cells + 1.06*through + vec2(4.7,9.1), 0.53*footprint);
                float thickness = clamp(0.74-0.48*gloss+0.22*interior.y+0.24*fresnel,0.12,1.0);
                // Refract the armour beneath the ice, not the wall behind
                // the wearer. Reject taps outside the same ice-covered UVs.
                vec2 buriedUV = uv + (through + 0.65*deep.yz)*(0.048*thickness);
                float buriedMask = 1.0-smoothstep(0.07,0.61,textureGrad(texture2,buriedUV,uvDx,uvDy).a);
                vec3 backing = mix(pixel.rgb,textureGrad(texture0,buriedUV,uvDx,uvDy).rgb*colDiffuse.rgb*tint.rgb,buriedMask);
                vec3 pigment = backing / max(0.10,max(backing.r,max(backing.g,backing.b)));
                vec3 absorption = vec3(2.25,0.82,0.36) + 2.6*(1.0-pigment);
                vec3 transmission = exp(-thickness*absorption);
                vec3 facetNormal = normalize(n + frame*interior.yz);
                float facet = pow(max(0.0,dot(reflect(-v,facetNormal),skyDir)),3.0);
                vec3 scatter = transmission*(0.26+0.38*deep.z+0.56*facet+0.36*backing*backing);
                scatter += deep.x * transmission * (0.32+0.38*gloss);
                scatter += interior.x * (0.40+0.70*gloss)*vec3(0.73,0.87,0.94);
                // Air caught in the textured outer crust scatters the key
                // and sky light. The dark clear patches show the buried dye.
                float frost = smoothstep(0.52,0.92,gloss+0.37*interior.y);
                scatter = mix(scatter,vec3(0.70,0.82,0.89),0.82*frost);
                vec3 core = scatter*(1.05*ambient*daylight+0.54*light);
                float reflection = 0.018 + 0.80*pow(1.0-clamp(dot(n,v),0.0,1.0),5.0);
                vec3 frozen = mix(core,environment,reflection) + 0.28*spec;
                radiance = mix(radiance,frozen,iceMask*smoothstep(0.04,0.42,gloss));
            }
        }
    }
    if (general && iceHall>.5 && surfaceState.y==-6.0 && (surfaceState.z==0.0 || surfaceState.z==-2.0)) {
        // Icefield's tiled snow gets a second WLD pass: 2 * base * detail.
        // Leave room for the bright detail texels before that multiplication.
        float sunlight = smoothstep(0.0,.32,skyOrbit.y)*smoothstep(0.0,.32,lit);
        vec3 excess = max(radiance-.135,vec3(0));
        radiance -= sunlight*excess*excess/(excess+.18);
        if (arenaEnhanced) {
            vec3 facet;
            float coverage = snowFacet(world,n,facet);
            if (coverage>0.0) {
                vec3 shine = daylight*vec3(1.0,.90,.75)*exposed*smoothstep(0.0,.12,dot(n,key))*iceGlint(facet,v,key);
                shine += lampColor*local*smoothstep(0.0,.12,dot(n,l))*iceGlint(facet,v,l);
                radiance += coverage*shine;
            }
        }
    }
    if (luminousIce) {
        // Buried fractures continue across the brush facets. Refract only
        // the inner layer so the painted outer crust stays on the surface.
        vec3 inside=world+.70*refract(-v,n,1.0/1.31);
        vec2 sheet=vec2(.62*inside.x-.41*inside.z+.19*inside.y,
                        .37*inside.y+.23*inside.z);
        sheet+=1.35*pixel.rg;
        vec3 inclusion=iceInterior(sheet,length(fwidth(sheet)));
        // At map scale keep broad changes continuous: use painted ice at
        // a second depth, not the random ID of an entire fracture cell.
        vec2 buriedUV=.18*inside.xz+inside.y*vec2(.074,-.098);
        // Placed props use an atlas. Keep their engraving and alpha mask
        // on the authored island rather than sampling unrelated paint.
        bool atlas=(int(-surfaceState.z) & 1)!=0;
        float buried=atlas ? gloss : texture(texture0,buriedUV).g;
        float frost=smoothstep(.44,.87,.42*gloss+.58*buried);
        float grazing=pow(1.0-clamp(dot(n,v),0.0,1.0),3.0);
        float vein=inclusion.x*smoothstep(.66,.86,buried);
        float facet=.40+.65*smoothstep(-.60,.85,dot(n,skyDir));
        // A longer path through the thick root absorbs more red light.
        // The tapered end and the milky inclusions transmit a paler blue.
        float thickness=smoothstep(1.0,15.0,world.y)*(1.0-.45*frost);
        vec3 transmission=exp(-thickness*vec3(1.6,.68,.23));
        radiance+=facet*transmission*mix(vec3(.016,.086,.20),vec3(.27,.58,.79),frost)
                  +vec3(.22,.41,.48)*(.7*vein+.65*grazing);
    }
    radiance += reflected;
    pixel.rgb = sqrt(radiance/(1.0+0.20*radiance));
}
void main() {
    shadeSurface();
#ifndef CEILING_ROOM
    if(modern>.5 && accessGrid.w>0.0 && shadowPass<.5 && chaosAura.y==0.0 && surfaceState.x<3.0) {
        vec3 delta=world-eye;
        float dist=length(delta);
        vec3 ray=delta/max(.0001,dist);
        vec3 solar=skyOrbit.w>.5 ? skyOrbit.xyz : sun;
        if(iceHall>.5) pixel.rgb=hallAir(pixel.rgb,eye,ray,dist,solar,cloudCover);
        pixel.rgb=passageAir(pixel.rgb,eye,ray,dist,solar,cloudCover);
    }
#endif
    if (panelCount < .5 || shadowPass > .5 || chaosAura.y > 0.0 || surfaceState.x >= 3.0) return;
    float transmission = windowSky().w;
    if (transmission <= .001) return;
    vec3 offset = world-eye;
    float dist = length(offset);
    vec3 ray = offset/max(dist,.0001);
    float path = 0.0;
#ifdef CEILING_ROOM
    vec3 key=windowKey();
    if (key.y<=.025) return;
    vec2 slope=key.xz/max(.15,key.y);
    // Shear both segment ends into the shared horizontal ceiling
    // basis. A disjoint box cannot contribute scattering on this ray.
    vec3 from=eye, to=world;
    from.xz-=eye.y*slope;
    to.xz-=world.y*slope;
    vec3 bottom=min(from,to),top=max(from,to);
    for (int i=0; i<int(panelCount); i++) {
        vec3 middle=panels[i].xyz;
        middle.xz-=middle.y*slope;
        vec2 width=panelFrames[i].xy+1.8;
        if (any(lessThan(middle.xz+width,bottom.xz)) ||
            any(greaterThan(middle.xz-width,top.xz))) continue;
        path+=panelShaft(i,ray,dist);
    }
#else
    for (int i=0; i<int(panelCount); i++) path += panelShaft(i,ray,dist);
#endif
    // Several aligned grilles should not wash out the view down a corridor.
    pixel.rgb = mix(pixel.rgb,normalize(windowBeamColor())*1.52,.18*transmission*(1.0-exp(-.17*path)));
}`

type sceneLights struct {
	terrain, solidBrush, creatures, solidSkins      lightingVariant
	roomBrush, fighter, fighterDepth                lightingVariant
	depthFunc                                       func(uint32)
	surfaceState                                    int32
	receivers                                       receiverMap
	windowWind, windowDiscs                         int32
	shader                                          rl.Shader
	modern, pass, region, receive, eye, lamp, color int32
	mask                                            rl.RenderTexture2D
	brushDepth                                      rl.Material
	size                                            int
	normals                                         int32
	materialLoc                                     int32
	arenaLoc                                        int32
	arenaMode                                       int
	materialMode, activeMaterialMode                float32
	aura, chaosSource                               int32
	auraTint, fireZoneLoc                           int32
	auraStrength                                    int32
	projectileFade, cameraFade                      int32
	decorSight                                      int32
	fireZones                                       [4]rl.Vector4
	panelCount, panelPositions, panelKey            int32
	panelFrames                                     int32
	healthCount, healthPositions                    int32
	torchGrid, sceneryClock, cavernIce, stageBounce int32
	lavaOrigin, lavaDims                            int32
	weaponLightLoc                                  int32
	crystalLightLoc                                 int32
	crystalLightsOn                                 bool
	weaponLightsOn                                  bool
	scenery                                         sunUniforms
	accessGrid                                      int32
	atmosphere                                      int32
	cloudCover                                      int32
	eventLight                                      int32
	iceHall                                         int32
	sky                                             skyRenderer
	passage                                         passageRenderer
	passageScreen                                   int32
	indoor                                          bool
	glow                                            rl.Texture2D
}

// DrawMesh manages material texture slots 0–11. Keep the shared shadow
// sampler outside them (OpenGL 3.3 guarantees at least 16 fragment units).
const shadowUnit int32 = 12
const windowNoiseUnit int32 = 7
const panelDepthUnit int32 = 13
const sceneryDepthUnit int32 = 14
const skyAccessUnit int32 = 15

func (l *sceneLights) receiveActorShadow(on bool) {
	rl.ActiveTextureSlot(shadowUnit)
	if on {
		rl.EnableTexture(l.mask.Texture.ID)
		l.scalar(l.receive, 1)
	} else {
		rl.DisableTexture()
		l.scalar(l.receive, 0)
	}
	rl.ActiveTextureSlot(0)
}

func newSceneLights(shader rl.Shader) *sceneLights {
	loc := func(name string) int32 { return rl.GetShaderLocation(shader, name) }
	if loc("modern") < 0 {
		return nil
	} // Raylib fell back to its default shader.
	shader.UpdateLocation(rl.ShaderLocMapRoughness, loc("garmentMask"))
	rl.EnableShader(shader.ID)
	rl.SetUniform(loc("cloudNoise"), []int32{windowNoiseUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("actorShadow"), []int32{shadowUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("panelDepth"), []int32{panelDepthUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("sceneryDepth"), []int32{sceneryDepthUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("doorDepth"), []int32{doorDepthUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("accessMap"), []int32{skyAccessUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("torchField"), []int32{torchUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("lavaAtlas"), []int32{lavaLightUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("receiverCache"), []int32{receiverUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.SetUniform(loc("passageAtlas"), []int32{passageUnit}, int32(rl.ShaderUniformSampler2d), 1)
	rl.DisableShader()
	l := &sceneLights{shader: shader, size: 512, materialLoc: loc("enhancedMaterials"), arenaLoc: loc("arenaReliefMode"), cameraFade: loc("cameraFade"), projectileFade: loc("projectileFade"), aura: loc("chaosAura"), chaosSource: loc("chaosSource"), auraTint: loc("chaosTint"), auraStrength: loc("auraStrength"), fireZoneLoc: loc("fireZones[0]"), normals: loc("modelNormals"), modern: loc("modern"), pass: loc("shadowPass"), region: loc("shadowRegion"), receive: loc("receiveShadow"), eye: loc("eye"), lamp: loc("lamp"), color: loc("lampColor")}
	l.setArenaRelief(defaultArenaRelief)
	l.brushDepth = rl.LoadMaterialDefault()
	l.surfaceState = loc("surfaceState")
	l.panelCount, l.panelPositions, l.panelKey = loc("panelCount"), loc("panels[0]"), loc("panelKey")
	l.panelFrames = loc("panelFrames[0]")
	l.healthCount, l.healthPositions = loc("healthLightCount"), loc("healthLights[0]")
	l.torchGrid, l.sceneryClock = loc("torchGrid"), loc("sceneryClock")
	l.cavernIce = loc("cavernIce")
	l.stageBounce = loc("stageBounce")
	l.decorSight = loc("decorSight")
	l.lavaOrigin, l.lavaDims = loc("lavaOrigin"), loc("lavaDims")
	l.weaponLightLoc = loc("weaponLights[0]")
	l.crystalLightLoc = loc("crystalLights[0]")
	l.scenery = findSunUniforms(l.shader)
	l.accessGrid = loc("accessGrid")
	l.atmosphere = loc("skyOrbit")
	l.windowWind, l.windowDiscs = loc("wind"), loc("discs")
	l.cloudCover = loc("cloudCover")
	l.eventLight = loc("eventLight")
	l.iceHall = loc("iceHall")
	l.passageScreen = loc("passageScreen")
	return l
}

func (l *sceneLights) setArenaRelief(mode int) {
	if l != nil && mode != l.arenaMode {
		l.arenaMode = mode
		l.scalar(l.arenaLoc, float32(mode))
	}
}

func (l *sceneLights) setEnhancedMaterials(on, displace bool) {
	value := float32(0)
	if on {
		value = 1
		if displace {
			value = 2
		}
	}
	if l == nil {
		drawDisplaced = false
		return
	}
	if l.materialMode == value {
		return
	}
	l.materialMode = value
	l.applyMaterialMode(value)
}

func (l *sceneLights) applyMaterialMode(value float32) {
	drawDisplaced = value == 2
	if l.activeMaterialMode == value {
		return
	}
	l.activeMaterialMode = value
	l.scalar(l.materialLoc, value)
}

// At this distance even the tallest plate bevel projects to less than a
// pixel. Keep its normal/height maps for shading and skip its extra geometry.
// Use the same decision for the shadow and colour passes.
func (l *sceneLights) fitRelief(camera rl.Camera3D, pos rl.Vector3) {
	l.fitReliefWithin(camera.Position, pos, reliefRangeSquared(camera))
}

func reliefRangeSquared(camera rl.Camera3D) float32 {
	if camera.Projection != rl.CameraPerspective || camera.Fovy <= 0 {
		return math.MaxFloat32
	}
	focal := float64(rl.GetRenderHeight()) / (2 * math.Tan(float64(camera.Fovy)*math.Pi/360))
	radius := float32(.018 * focal)
	return radius * radius
}

func (l *sceneLights) fitReliefWithin(eye, pos rl.Vector3, radiusSquared float32) {
	mode := l.materialMode
	pos.Y += 1
	if mode == 2 && rl.Vector3DistanceSqr(eye, pos) > radiusSquared {
		mode = 1
	}
	l.applyMaterialMode(mode)
}

func (l *sceneLights) setShadowSize(size int) {
	if l == nil || l.size == size {
		return
	}
	if l.mask.ID != 0 {
		rl.UnloadRenderTexture(l.mask)
		l.mask = rl.RenderTexture2D{}
	}
	l.size = size
}

func (l *sceneLights) close() {
	if l == nil {
		return
	}
	l.sky.close()
	l.passage.close()
	l.receivers.close()
	for _, p := range l.variants() {
		p.close()
	}
	rl.UnloadMaterial(l.brushDepth)
	if l.mask.ID != 0 {
		rl.UnloadRenderTexture(l.mask)
	}
	if l.glow.ID != 0 {
		rl.UnloadTexture(l.glow)
	}
}

func (l *sceneLights) scalar(loc int32, v float32) {
	l.uniform(loc, []float32{v}, rl.ShaderUniformFloat)
}

func (s *scene) actorShadow(actor *geometry, pos rl.Vector3, facing float32, camera rl.Camera3D) bool {
	l := s.lights
	if l == nil || l.size == 0 || s.classicLight || actor == nil || actor.class == nil {
		return false
	}
	if l.mask.ID == 0 {
		l.mask = rl.LoadRenderTexture(int32(l.size), int32(l.size))
	}
	if !rl.IsRenderTextureValid(l.mask) {
		return false
	}
	height := max(float32(.8), actor.bounds.Max.Y-actor.bounds.Min.Y)
	s.setSkyOrbit()
	l.useCeilingLights(s.level, pos)
	l.fitRelief(camera, pos)
	l.uniform(l.region, []float32{pos.X, pos.Y + height*.5, pos.Z, max(float32(2.1), height*1.65)}, rl.ShaderUniformVec4)
	l.scalar(l.pass, 1)
	rl.BeginTextureMode(l.mask)
	rl.ClearBackground(rl.White)
	rl.BeginMode3D(camera)
	actor.drawActor(pos, facing)
	rl.EndMode3D()
	rl.EndTextureMode()
	l.scalar(l.pass, 0)
	return true
}

type magicLight struct {
	pos, color     rl.Vector3
	strength, halo float32
}

type chaosAuraMode uint8

const (
	auraOff chaosAuraMode = iota
	auraReady
	auraTransformed
)

func (s *scene) chaosAuraFor(actor *geometry) chaosAuraMode {
	if s.actor == nil || actor == nil || actor.class == nil {
		return auraOff
	}
	if actor == s.actor.chaosForm {
		return auraTransformed
	}
	if actor == s.actor && s.level != nil && (s.level.duelChaosReady || s.level.waves.chaosReady()) {
		return auraReady
	}
	return auraOff
}

// Position, colour and the smith's fire emitters belong to each actor.
// A second player can transform into a different class in the same frame.
func (l *sceneLights) setActorAura(actor *geometry, pos rl.Vector3, angle float32, aura chaosAuraMode) {
	var height float32
	if aura != auraOff {
		height = max(.8, actor.bounds.Max.Y-actor.bounds.Min.Y)
		tint := actor.class.chaosTint
		fire := float32(0)
		if aura == auraTransformed && actor.class.id == "blacksmith" {
			fire = 1
			l.fireZones = actor.armFireZones(pos, angle)
			var zones [16]float32
			for i, z := range l.fireZones {
				copy(zones[i*4:], []float32{z.X, z.Y, z.Z, z.W})
			}
			l.uniforms(l.fireZoneLoc, zones[:], rl.ShaderUniformVec4, 4)
		}
		l.uniform(l.auraTint, []float32{tint[0], tint[1], tint[2], fire}, rl.ShaderUniformVec4)
		strength := float32(1)
		if aura == auraReady {
			strength = .40
		}
		l.scalar(l.auraStrength, strength)
	}
	l.uniform(l.chaosSource, []float32{pos.X, pos.Y, pos.Z, height}, rl.ShaderUniformVec4)
}

func (s *scene) lighting(camera rl.Camera3D, actor *geometry, pos rl.Vector3, angle float32, cast *mageCast, aura chaosAuraMode) magicLight {
	l := s.lights
	if l == nil {
		return magicLight{}
	}
	l.fitRelief(camera, pos)
	s.setWeaponLighting()
	l.setCrystalLights(s.level, camera.Position)
	l.scalar(l.receive, 0)
	s.setSkyOrbit()
	if s.smoothModels {
		l.scalar(l.normals, 1)
	} else {
		l.scalar(l.normals, 0)
	}
	l.uniform(l.eye, []float32{camera.Position.X, camera.Position.Y, camera.Position.Z}, rl.ShaderUniformVec3)
	l.setActorAura(actor, pos, angle, aura)
	if s.classicLight {
		l.scalar(l.modern, 0)
		l.useCeilingLights(nil, pos)
		return magicLight{}
	}
	l.useCeilingLights(s.level, pos)
	l.scalar(l.modern, 1)
	bounce := float32(0)
	if s.level.inStage() {
		bounce = 1
	}
	l.scalar(l.stageBounce, bounce)
	if l.indoor {
		l.sky.load()
		if l.sky.noise.ID != 0 {
			rl.ActiveTextureSlot(windowNoiseUnit)
			rl.EnableTexture(l.sky.noise.ID)
			rl.ActiveTextureSlot(0)
			setSkyWeather(l.shader, l.windowWind, l.windowDiscs, s.level.skySeconds, camera.Position)
		}
	}
	l.setHealthLights(s.level, camera.Position)
	l.useTorches(s.level)
	if !l.indoor && l.terrain.grain.ID != 0 {
		// Panel noise and grain are used on disjoint maps.
		rl.ActiveTextureSlot(windowNoiseUnit)
		rl.EnableTexture(l.terrain.grain.Texture.ID)
		rl.ActiveTextureSlot(0)
	}
	l.useLavaLight(s.level)
	var shadow arenaSunShadow
	if s.level != nil {
		s.level.updateDoorShadows(rl.GetTime())
		shadow = s.level.sunShadow
	}
	if shadow.depth.ID != 0 {
		if ds := shadow.moving; ds != nil && ds.texture.ID != 0 {
			rl.ActiveTextureSlot(doorDepthUnit)
			rl.EnableTexture(ds.texture.ID)
		}
		rl.ActiveTextureSlot(sceneryDepthUnit)
		rl.EnableTexture(shadow.depth.ID)
		rl.ActiveTextureSlot(skyAccessUnit)
		rl.EnableTexture(shadow.access.ID)
		rl.ActiveTextureSlot(0)
	}
	var seconds float64
	if s.level != nil {
		seconds = s.level.skySeconds
	}
	l.scenery.set(l.shader, &shadow, seconds)
	for _, p := range l.variants() {
		if p.shader.ID != 0 {
			p.scenery.set(p.shader, &shadow, seconds)
		}
	}
	grid := shadow.grid
	l.uniform(l.accessGrid, []float32{grid.X, grid.Y, grid.Z, grid.W}, rl.ShaderUniformVec4)
	fx := magicLight{color: rl.NewVector3(1, .28, .075)}
	if actor != nil && actor.class != nil && actor.class.id == "mage" && actor.weapons[actor.weaponSlot].MeshCount != 0 {
		slot := actor.weaponSlot
		wandHeld := actor.weaponInHand(0)
		if wandHeld {
			slot = 0
		}
		p := rl.Vector3Transform(actor.weaponTip[slot], actor.weaponTransform(&actor.class.gear[slot]))
		fx.pos = rl.Vector3Add(pos, rl.Vector3RotateByAxisAngle(p, up, angle*rl.Deg2rad))
		if wandHeld {
			fx.strength = 1.6 + .12*float32(math.Sin(rl.GetTime()*3))
			fx.halo = .38
		}
	}
	if cast != nil && (cast.charging != noSpell || cast.flying != noSpell || cast.flash > 0) {
		spell := cast.flying
		fx.strength, fx.halo = 5, .52
		if cast.charging != noSpell {
			spell = cast.charging
			fx.strength, fx.halo = 1+cast.held*2, .20+cast.held*.16
		} else {
			fx.pos = cast.pos
			if cast.flash > 0 {
				spell = cast.last
				fx.strength = 5 * cast.flash / .28
				fx.halo = 0 // drawSpell provides the core and the expanding sparks
			}
		}
		if spell == magicBomb {
			fx.color = rl.NewVector3(.28, .45, 1)
		}
		if cast.flying == fireBall || cast.charging == fireBall {
			fx.halo = 0 // the two visible light sources follow their own collision paths
		}
	} else if cast != nil && len(cast.bombs) > 0 {
		b := cast.bombs[len(cast.bombs)-1]
		fx.pos, fx.color = b.pos, rl.NewVector3(.28, .45, 1)
		fx.strength, fx.halo = 5*b.scale(), .52*b.scale()
		if b.flash > 0 {
			fx.strength *= b.flash / flameFlashTime
			fx.halo = 0
		}
	}
	l.uniform(l.lamp, []float32{fx.pos.X, fx.pos.Y, fx.pos.Z, fx.strength}, rl.ShaderUniformVec4)
	l.uniform(l.color, []float32{fx.color.X, fx.color.Y, fx.color.Z}, rl.ShaderUniformVec3)
	return fx
}

func (s *scene) setWeaponLighting() {
	l := s.lights
	var data [12]float32
	if s.onFloor && !s.showSector && s.level != nil && s.actor != nil && s.level.combatFX.edges > 0 && !s.showingGuideVictory() {
		f := &s.level.combatFX
		if power := s.weaponFirePower(); power > 0 && len(s.actor.flameSites) > 0 {
			head := f.trail[f.edges-1]
			center := rl.Vector3Lerp(head.inner, head.outer, .5)
			flicker := float32(math.Sin(rl.GetTime()*13)) * .06
			data[0], data[1], data[2], data[3] = center.X, center.Y+.06, center.Z, power*(3.6+flicker)
		}
		if center, energy := f.swingLight(); energy > 0 {
			data[4], data[5], data[6], data[7] = center.X, center.Y, center.Z, 2.1*energy
			tint := s.actor.class.chaosTint
			copy(data[8:11], tint[:])
		}
	}
	on := data[3] > 0 || data[7] > 0
	if on || l.weaponLightsOn {
		l.uniforms(l.weaponLightLoc, data[:], rl.ShaderUniformVec4, 3)
		l.weaponLightsOn = on
	}
}

// Reuse the two crossing waves of the transformed Chaos shell on the weapon. Draw it
// before the solid weapon so the material remains visible inside the outline.
func (l *sceneLights) drawChargingWeapon(actor *geometry, pos rl.Vector3, facing float32, seconds float64, power float32) {
	model := actor.weapons[0]
	if model.MeshCount == 0 {
		return
	}
	hand, ok := actor.weaponPose(0)
	if !ok {
		return
	}
	model.Transform = rl.MatrixMultiply(affineMatrix(hand), actor.model.Transform)
	tint := actor.class.chaosTint
	l.uniform(l.auraTint, []float32{tint[0], tint[1], tint[2], 0}, rl.ShaderUniformVec4)
	l.scalar(l.auraStrength, 1)
	phase := float32(math.Mod(seconds*1.9, 2*math.Pi))
	rl.DisableDepthMask()
	model = reliefDrawView(model, true)
	// Both layers use the actual weapon silhouette: a soft outer crest and
	// a brighter rim close to the metal, including around the maul head.
	for _, layer := range [...]struct{ weight, width float32 }{{.38, .082}, {.95, .047}} {
		rl.SetShaderValue(l.shader, l.aura, []float32{layer.weight * power, layer.width * power, phase, .55 * power}, rl.ShaderUniformVec4)
		drawBMPass(model, pos, up, facing, rl.NewVector3(1, 1, 1), rl.White, false)
	}
	rl.EnableDepthMask()
	rl.SetShaderValue(l.shader, l.aura, []float32{0, 0, 0, 0}, rl.ShaderUniformVec4)
	l.scalar(l.auraStrength, .40) // the normal hero may also have the Chaos-ready glow
}

func (l *sceneLights) drawChaosActor(actor *geometry, pos rl.Vector3, facing float32, seconds float64, camera rl.Camera3D, aura chaosAuraMode) {
	speed := 2.35
	width, blur := float32(.060), float32(.85)
	// Most of the energy hugs the silhouette; the widest tap is a soft fringe.
	kernel := []float32{.55, .32, .13}
	if aura == auraReady {
		speed = 1.8
		width, blur = .040, .35
		kernel = []float32{.25, .5, .25}
	}
	phase := float32(math.Mod(seconds*speed, 2*math.Pi))
	setAura := func(weight, width, offset float32) {
		rl.SetShaderValue(l.shader, l.aura, []float32{weight, width, phase, offset}, rl.ShaderUniformVec4)
	}
	// Binomial taps blur only the wave. The shader weights
	// transmittance so overlapping taps preserve the band's opacity.
	rl.DisableDepthMask()
	middle := len(kernel) / 2
	for i, weight := range kernel {
		setAura(weight, width, blur*float32(i-middle)/float32(middle))
		actor.drawActorMeshes(pos, facing, true)
	}
	rl.EnableDepthMask()
	setAura(1, 0, 0)
	actor.drawActor(pos, facing)
	setAura(0, 0, 0)
	if aura == auraTransformed && actor.armFire.ID != 0 {
		actor.drawArmFire(camera, l.fireZones, seconds)
	}
}

func (l *sceneLights) glowTexture() rl.Texture2D {
	if l.glow.ID == 0 {
		img := rl.GenImageGradientRadial(64, 64, .02, rl.White, rl.Blank)
		l.glow = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(l.glow, rl.FilterBilinear)
	}
	return l.glow
}

func (l *sceneLights) drawHalo(cam rl.Camera3D, fx magicLight) {
	if fx.halo <= 0 {
		return
	}
	glow := l.glowTexture()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	c := rl.NewColor(uint8(fx.color.X*255), uint8(fx.color.Y*255), uint8(fx.color.Z*255), 200)
	rl.DrawBillboard(cam, glow, fx.pos, fx.halo, c)
	rl.DrawBillboard(cam, glow, fx.pos, fx.halo*.35, rl.White)
	rl.EndBlendMode()
	rl.EnableDepthMask()
}
