package main

// Icefield v292: main_wall03 forms the octagonal central hall and the
// 30 x 12 m light well, from Y=20 to Y=30. Three center_p crossbeams
// span its width at X=-8, 0, 8 between Y=24 and Y=27. Use the same
// aperture for the moving patch of light and the visible air above it.
const icefieldSkylight = `
uniform float iceHall;
float hallShelter(vec3 p) {
    vec2 a=abs(p.xz);
    float wall=max(max(a.x,a.y)-30.0,(a.x+a.y-42.43)*.7071);
    float well=max(a.x-15.0,a.y-6.0);
    float roof=mix(30.0,20.0,smoothstep(0.0,.45,well));
    return (1.0-smoothstep(-.05,1.0,wall))*(1.0-smoothstep(roof,roof+.45,p.y))*smoothstep(-1.0,0.0,p.y);
}

float throughSkylight(vec3 p,vec3 key,float softness) {
    if(key.y<.04) return 0.0;
    vec2 slope=key.xz/key.y;
    vec2 lip=p.xz+max(0.0,20.0-p.y)*slope;
    vec2 rim=p.xz+max(0.0,30.0-p.y)*slope;
    vec2 edge=max(abs(lip),abs(rim))-vec2(15,6);
    float open=1.0-smoothstep(-softness,softness,max(edge.x,edge.y));
    if(p.y<27.0) {
        float a=p.x+max(0.0,24.0-p.y)*slope.x;
        float b=p.x+(27.0-p.y)*slope.x;
        float mid=.5*(a+b),beam=8.0*clamp(round(mid/8.0),-1.0,1.0);
        float gap=abs(mid-beam)-.5*abs(a-b)-1.0;
        open*=smoothstep(-softness,softness,gap);
    }
    if(p.y<7.98) {
        vec2 deck=p.xz+(8.0-p.y)*slope;
        // The raised central walkway separates the lower chambers.
        open*=smoothstep(-softness,softness,max(abs(deck.y)-7.0,abs(deck.x)-22.5));
    }
    return open;
}

vec3 hallAir(vec3 rgb,vec3 eyePos,vec3 ray,float farthest,vec3 solar,float cover) {
    vec3 key=solar.y>=0.0 ? solar : -solar;
    if(key.y<.06) return rgb;
    // Clip to the hall and the first visible surface. The integration is
    // in metres, so looking through a beam sideways gives it thickness.
    vec3 inv=mix(vec3(-1),vec3(1),greaterThanEqual(ray,vec3(0)))/max(abs(ray),.00001);
    vec3 a=(vec3(-30,0,-30)-eyePos)*inv,b=(vec3(30,30,30)-eyePos)*inv;
    vec3 lo=min(a,b),hi=max(a,b);
    float first=max(0.0,max(lo.x,max(lo.y,lo.z))),last=min(farthest,min(hi.x,min(hi.y,hi.z)));
    if(first>=last) return rgb;
    float stride=(last-first)/12.0,path=0.0;
    for(int i=0;i<12;i++) {
        vec3 p=eyePos+ray*(first+(float(i)+.5)*stride);
        path+=throughSkylight(p,key,.8)*hallShelter(p)*stride;
    }
    float day=smoothstep(-.16,.20,solar.y);
    vec3 tint=mix(vec3(.54,.66,.82),vec3(1,.90,.72),day);
    float haze=.17*(1.0-exp(-.15*path))*smoothstep(.06,.34,key.y)*(1.0-.82*cover)*mix(.28,1.0,day);
    return mix(rgb,tint,haze);
}
`
