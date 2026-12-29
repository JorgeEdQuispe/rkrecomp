package main

const skyVisibilityShader = `
uniform sampler2D accessMap;
uniform vec4 accessGrid;
uniform vec3 accessSpacing;
uniform vec4 zenithRegion;
uniform vec4 skyRegions[8];
uniform sampler2D doorDepth;
uniform vec4 doorRegions[6];
uniform vec3 doorSun;
float doorVisibility(vec3 p,int i,vec2 slope) {
    vec4 region=doorRegions[i];
    vec2 uv=(p.xz-p.y*slope-region.xy)/region.z;
    if(any(lessThan(uv,vec2(0))) || any(greaterThanEqual(uv,vec2(1)))) return 1.0;
    int side=textureSize(doorDepth,0).x/2;
    ivec2 origin=i<2 ? ivec2(i*side,0) : ivec2((i-2)*side/2,side);
    int size=i<2 ? side : side/2;
    vec3 packedDepth=texelFetch(doorDepth,origin+ivec2(uv*size),0).rgb;
    float h=dot(packedDepth,vec3(16711680,65280,255))*.01;
    return h==0.0 ? 1.0 : 1.0-smoothstep(.08,.32,h-(p.y-region.w));
}
float doorSky(vec3 p) {
    return .25*(doorVisibility(p,2,vec2(1,0))+doorVisibility(p,3,vec2(0,1))
               +doorVisibility(p,4,vec2(-1,0))+doorVisibility(p,5,vec2(0,-1)));
}
uniform sampler2D sceneryDepth;
uniform vec4 sunRegions[2],sunTiles[2];
uniform float sunBlend,sunDepthStep;
ivec2 tileOrigin(vec4 tile) {
    int slot=int(tile.z)-1,size=int(tile.w);
    return slot<0 ? ivec2(0) : ivec2(slot%2,2+slot/2)*size;
}
float terrainHeight(ivec2 texel) {
    vec3 depth=texelFetch(sceneryDepth,texel,0).rgb;
    return dot(depth,vec3(16711680,65280,255))*.01;
}
// Direct-sun tiles contain two caster planes and their subpixel coverage.
// Sky and door tiles retain their original centimetre depth encoding.
float sunHeight(vec2 packedRG) {
    return dot(packedRG,vec2(65280,255))*sunDepthStep;
}
vec3 sunLayers(vec4 depth) {
    float a=round(depth.a*255.0), count=floor(a/16.0);
    return vec3(sunHeight(depth.rg),(depth.b*4080.0+a-16.0*count)*(16.0*sunDepthStep),count/16.0);
}
float sunCover(vec3 layers,float receiver,vec2 bias) {
    vec2 blocked=smoothstep(vec2(bias.x),vec2(bias.y),layers.xy-receiver)*sign(layers.xy);
    return mix(blocked.x,blocked.y,layers.z);
}
float airSun(vec3 p,int i) {
    vec4 r=sunRegions[i],t=sunTiles[i];
    vec2 uv=(p.xz-p.y*t.xy-r.xy)/r.z;
    if(any(lessThan(uv,vec2(0))) || any(greaterThanEqual(uv,vec2(1)))) return 1.0;
    float h=sunHeight(texelFetch(sceneryDepth,tileOrigin(t)+ivec2(uv*t.w),0).rg);
    // Unlike a surface, an air sample cannot shadow itself. A bias toward
    // the sun would turn the last centimetres below a solid roof into mist.
    return h==0.0 ? 1.0 : smoothstep(0.0,.05,p.y-r.w-h);
}
// Compare at the centre of each depth texel on the receiver's actual
// plane. On a slope, neighbouring samples of the ground have different
// heights even with nothing overhead.
vec2 zenithVisibility(vec3 p,vec3 face) {
    ivec2 atlas=textureSize(sceneryDepth,0);
    int side=atlas.x/2;
    vec2 uv=(p.xz-zenithRegion.xy)/zenithRegion.z;
    vec2 at=uv*side-.5, f=fract(at);
    ivec2 base=ivec2(floor(at));
    float blocked=0.0, opening=1.0;
    for(int i=0;i<4;i++) {
        ivec2 corner=ivec2(i%2,i/2), tap=base+corner;
        if(any(lessThan(tap,ivec2(0))) || any(greaterThanEqual(tap,ivec2(side)))) continue;
        vec2 offset=(vec2(tap)-at)*(zenithRegion.z/side);
        float y=p.y-zenithRegion.w;
        if(face.y>.04) y-=dot(face.xz,offset)/face.y;
        float h=terrainHeight(ivec2(0,atlas.y-side)+tap);
        vec2 weight=mix(1.0-f,f,vec2(corner));
        if(h>0.0) {
            float cover=smoothstep(.012,.035,h-y);
            blocked+=weight.x*weight.y*cover;
            opening=min(opening,1.0-cover);
        }
    }
    // Sky fill can see a partial opening. A shaft needs all four taps to
    // see through it: one uncovered texel along a wall isn't a skylight.
    return vec2(1.0-blocked,opening);
}
// The air grid interpolates between probes as much as a metre apart.
// Bound its estimate using depth at the actual receiver, on the same
// eight oblique projections retained by bakeSkyAccess, plus the zenith.
float supportedSky(vec3 p, vec3 face, float soft, float overhead) {
    const vec2 slope[8]=vec2[8](vec2(-.23716273,.21726048),vec2(.32195558,.41993405),
        vec2(.61066525,-.38845525),vec2(-.43294676,-.83361265),vec2(-1.11747929,.46127920),
        vec2(.47843833,1.52533679),vec2(2.26958940,-.49896286),vec2(-.71551724,-5.52159715));
    if (soft<=.001) return soft;
    int size=textureSize(sceneryDepth,0).x/4;
    // A ray behind the receiver sees the outer face of a thin wall as
    // the nearest caster. It cannot provide sky fill on the room side.
    float support=face.y>0.0 ? overhead : 0.0;
    for (int i=0;i<8;i++) {
        float facing=dot(face,vec3(slope[i].x,1.0,slope[i].y));
        if(facing<=0.0) continue;
        vec4 region=skyRegions[i];
        vec2 uv=(p.xz-p.y*slope[i]-region.xy)/region.z;
        float open=1.0;
        if(all(greaterThanEqual(uv,vec2(0))) && all(lessThan(uv,vec2(1)))) {
            ivec2 tap=ivec2(uv*size);
            float h=terrainHeight(ivec2(2+i%2,i/2)*size+tap);
            vec2 offset=((vec2(tap)+.5)-uv*size)*(region.z/size);
            float y=p.y-region.w;
            if(facing>.04) y-=dot(face.xz,offset)/facing;
            if(h>0.0) open=1.0-smoothstep(.012,.035,h-y);
        }
        // Projected texels span a long strip of wall at grazing incidence.
        // Such a direction contributes proportionally little irradiance.
        support+=open*clamp(facing*inversesqrt(1.0+dot(slope[i],slope[i]))*4.0,0.0,1.0);
        if(support*.25>=soft) return soft;
    }
    return min(soft,support*.25);
}
float overheadLight(vec3 p, vec3 face) {
    ivec2 atlas=textureSize(sceneryDepth,0);
    int size=atlas.x/2;
    float texel=zenithRegion.z/float(size);
    vec2 at=(p.xz-zenithRegion.xy)/texel-.5;
    // Interpolate visibility, not packed height. A world-space footprint
    // gives the patch a continuous penumbra as the receiver moves.
    float width=max(.9,zenithRegion.z/float(size));
    vec2 cell=(p.xz-zenithRegion.xy)/width,blend=smoothstep(vec2(0),vec2(1),fract(cell));
    float visible=0.0;
    for(int i=0;i<4;i++) {
        vec2 corner=vec2(i%2,i/2);
        vec2 weight=mix(1.0-blend,blend,corner);
        ivec2 tap=ivec2(floor((floor(cell)+corner)*(width*float(size)/zenithRegion.z)));
        float h=0.0;
        if(all(greaterThanEqual(tap,ivec2(0))) && all(lessThan(tap,ivec2(size))))
            h=terrainHeight(tap+ivec2(0,atlas.y-size));
        float y=p.y-zenithRegion.w;
        if(face.y>.04) y-=dot(face.xz,(vec2(tap)-at)*texel)/face.y;
        visible+=weight.x*weight.y*(h==0.0 ? 1.0 : 1.0-smoothstep(.012,.035,h-y));
    }
    if(doorSun.z>.5) visible*=doorVisibility(p,1,vec2(0));
    return visible;
}
vec2 accessUV(vec2 xz,float layer,vec2 size) {
    return (vec2(mod(layer,8.0),floor(layer/8.0))*size+clamp(xz,vec2(0),size-1.0)+.5)/(size*vec2(8,6));
}
vec3 sampleAccess(vec3 p) {
    vec3 cell=(p-accessGrid.xyz)/accessSpacing;
    vec2 size=vec2(textureSize(accessMap,0))/vec2(8,6);
    if(any(lessThan(cell,vec3(0))) || any(greaterThan(cell,vec3(size.x-1.0,47,size.y-1.0)))) return vec3(1,1,0);
    float layer=floor(cell.y);
    return mix(textureLod(accessMap,accessUV(cell.xz,layer,size),0).rgb,
               textureLod(accessMap,accessUV(cell.xz,min(47.0,layer+1.0),size),0).rgb,fract(cell.y));
}
`
const passageDensity = skyVisibilityShader + `
float passageSpill(vec3 p,vec3 solar) {
    vec3 access=sampleAccess(p);
    // Air at the boundary catches light from the opening. A wall in
    // front of the opening clips the integration at the fragment.
    // Only air beneath cover or near a threshold catches a shaft.
    // Check the actual roof at each sample: a small opening can be
    // much narrower than a cell of the indirect illumination grid.
    float enclosure=max(1.0-access.r,access.b*.55);
    if(enclosure<.02) return 0.0;
    float beam=airSun(p,0);
    if(sunBlend>.001) beam=mix(beam,airSun(p,1),sunBlend);
    // A volume probe at the height of a roof interpolates with open air
    // above it. Check the actual column before adding diffuse sky haze.
    vec2 uv=(p.xz-zenithRegion.xy)/zenithRegion.z;
    float overhead=1.0;
    if(all(greaterThanEqual(uv,vec2(0))) && all(lessThan(uv,vec2(1)))) {
        ivec2 atlas=textureSize(sceneryDepth,0);
        int side=atlas.x/2;
        float roof=terrainHeight(ivec2(0,atlas.y-side)+ivec2(uv*side));
        if(roof>0.0) overhead=smoothstep(0.0,.05,p.y-zenithRegion.w-roof);
    }
    if(doorSun.z>.5) {
        beam*=doorVisibility(p,0,doorSun.xy);
        overhead*=doorVisibility(p,1,vec2(0));
    }
    float spill=enclosure*(beam*smoothstep(.02,.30,abs(solar.y))+(.12*access.r+.48*access.g)*overhead);
    if(iceHall>.5) spill*=1.0-hallShelter(p);
    return spill;
}

float passageFog(vec3 eyePos,vec3 ray,float distanceToSurface,vec3 solar) {
    if(accessGrid.w<=0.0) return 0.0;
    float segment=min(distanceToSurface,40.0),path=0.0;
    // Samples outside the baked volume are fully exposed and contribute
    // nothing. Clip the march, keeping the original sample positions.
    vec2 size=vec2(textureSize(accessMap,0))/vec2(8,6);
    vec3 extent=vec3(size.x-1.0,47.0,size.y-1.0)*accessSpacing;
    vec3 inv=mix(vec3(-1),vec3(1),greaterThanEqual(ray,vec3(0)))/max(abs(ray),vec3(1e-8));
    vec3 a=(accessGrid.xyz-eyePos)*inv, b=(accessGrid.xyz+extent-eyePos)*inv;
    vec3 lo=min(a,b), hi=max(a,b);
    float enter=max(0.0,max(lo.x,max(lo.y,lo.z))), leave=min(segment,min(hi.x,min(hi.y,hi.z)));
    if(enter>leave) return 0.0;
    // A short eye ray spans only a few probes. Use sub-cell intervals
    // and integrate the last partial interval as the camera advances.
    float stride=max(segment/14.0,min(.5,.5*accessGrid.w));
    for(int i=int(floor(enter/stride));i<14;i++) {
        float start=float(i)*stride;
        float lengthInAir=min(segment-start,stride);
        if(start>leave || lengthInAir<=0.0) break;
        vec3 p=eyePos+ray*(start+.5*lengthInAir);
        path+=passageSpill(p,solar)*lengthInAir;
    }
    return 1.0-exp(-.24*path);
}
`
const skyAccessShader = passageDensity + `
uniform sampler2D passageAtlas;
uniform vec2 passageScreen; // reciprocal viewport dimensions when the grid is ready
vec4 fogSlice(ivec2 size,int layer,vec2 cell) {
    ivec2 tile=ivec2(layer%4,layer/4)*size;
    return textureLod(passageAtlas,(vec2(tile)+cell)/(4.0*vec2(size)),0);
}
vec3 passageAir(vec3 rgb,vec3 eyePos,vec3 ray,float dist,vec3 solar,float cover) {
    float fog;
    if(passageScreen.x>0.0) {
        const ivec2 size=ivec2(128,80);
        vec2 cell=clamp(gl_FragCoord.xy*passageScreen*vec2(size),vec2(.5),vec2(size)-.5);
        float layer=sqrt(clamp(dist/40.0,0.0,1.0))*15.0;
        int i=int(layer);
        float start=40.0*float(i*i)/225.0;
        vec4 interval=fogSlice(size,i,cell);
        float t=3.0*clamp((min(dist,40.0)-start)*225.0/(40.0*float(2*i+1)),0.0,1.0);
        int j=clamp(int(t),0,2);
        fog=interval[j];
        float after=interval[j+1];
        // The next probe may be behind the visible rock or ceiling.
        // Only add a smooth, bounded residual to the completed fraction.
        // At 14% opacity even a fully backlit probe adds < 1/255 here.
        fog+=clamp(after-fog,0.0,.025)*clamp(t-float(j),0.0,1.0);
    } else fog=passageFog(eyePos,ray,dist,solar);
    float day=smoothstep(-.16,.20,solar.y);
    fog*=(1.0-.55*cover)*mix(.25,1.0,day);
    return mix(rgb,mix(vec3(.52,.64,.81),vec3(.98,.91,.78),day),.14*fog);
}
`
