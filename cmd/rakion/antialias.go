package main

// FXAA blends samples along high-contrast edges in the completed 3D image.
// The texel step follows the source resolution even when the window is larger.
const fxaaFragment = `#version 330
in vec2 fragTexCoord;
uniform sampler2D texture0;
out vec4 pixel;

float luma(vec3 rgb) { return dot(rgb, vec3(0.299, 0.587, 0.114)); }

void main() {
    vec2 uv = fragTexCoord;
    vec2 texel = 1.0 / vec2(textureSize(texture0, 0));
    vec3 center = texture(texture0, uv).rgb;
    float nw = luma(texture(texture0, uv + texel * vec2(-1,  1)).rgb);
    float ne = luma(texture(texture0, uv + texel * vec2( 1,  1)).rgb);
    float sw = luma(texture(texture0, uv + texel * vec2(-1, -1)).rgb);
    float se = luma(texture(texture0, uv + texel * vec2( 1, -1)).rgb);
    float low = min(luma(center), min(min(nw, ne), min(sw, se)));
    float high = max(luma(center), max(max(nw, ne), max(sw, se)));
    if (high - low < max(0.03125, high * 0.125)) {
        pixel = vec4(center, 1.0);
        return;
    }

    // Perpendicular to the local brightness gradient (texture Y points up).
    vec2 along = vec2((sw + se) - (nw + ne), (ne + se) - (nw + sw));
    float damping = max((nw + ne + sw + se) / 32.0, 1.0 / 128.0);
    vec2 span = texel * clamp(along / (min(abs(along.x), abs(along.y)) + damping), -8.0, 8.0);
    vec3 inner = 0.5 * (texture(texture0, uv - span / 6.0).rgb +
                        texture(texture0, uv + span / 6.0).rgb);
    vec3 wide = inner * 0.5 + 0.25 * (texture(texture0, uv - span * 0.5).rgb +
                                     texture(texture0, uv + span * 0.5).rgb);
    float brightness = luma(wide);
    pixel = vec4(brightness < low || brightness > high ? inner : wide, 1.0);
}`
