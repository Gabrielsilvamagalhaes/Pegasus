/** One triangle over all of the canvas. */
export const glassVertexShader = 'attribute vec2 at;void main(){gl_Position=vec4(at,0.,1.);}'

/** The most panes in one drawing. The shader needs a fixed number. */
export const mostPanes = 18

/**
 * Draws the wallpaper, and each pane as a lens over it. CSS cannot bend what is behind an
 * element in WebKitGTK (https://bugs.webkit.org/show_bug.cgi?id=245510), so the wallpaper
 * is a function here, and a pane asks for its color at another place near its edges.
 * `readable` keeps every pane dark, or light, enough for its text whatever is behind it.
 */
export const glassFragmentShader = `precision highp float;
uniform vec2 size, origin;
uniform float ratio, high, time, isLight, isOver;
uniform vec3 pointer, ripple, ground;
uniform vec4 panes[${mostPanes}], looks[${mostPanes}];
uniform int count;

// How see-through the glass is, from 0 to 1 for the most tinted.
const float tint = .35;

vec3 hue(int i) {
  if (i == 0) return vec3(.039, .102, .345);
  if (i == 1) return vec3(.071, .247, .706);
  if (i == 2) return vec3(.122, .561, .839);
  if (i == 3) return vec3(.416, .294, .878);
  if (i == 4) return vec3(.827, .353, .612);
  return vec3(.078, .157, .435);
}

// Five waves over each other. A larger softness is a wallpaper seen through frost.
vec3 wallpaper(vec2 p, float softness) {
  vec2 u = p / size;
  vec3 color = mix(hue(0), hue(1), u.y);
  for (int i = 0; i < 5; i++) {
    float f = float(i);
    float crest = .02 + .2 * f + .045 * sin(u.x * 5.2 - time * .31 + f * 2.4)
      + (.1 + .02 * f) * sin(u.x * (2.3 + .55 * f) + f * 1.9 + time * (.22 + .05 * f));
    float depth = (u.y - crest) * size.y;
    vec3 wave = hue(i + 1) * (.86 + .46 * exp(-max(depth, 0.) / 70.));
    wave *= mix(1., isLight > .5 ? .9 : .62, smoothstep(40., 330., depth));
    color = mix(color, wave, smoothstep(-softness, softness, depth));
  }
  return isLight > .5 ? mix(color, vec3(1.), .6) : color;
}

float roundedBox(vec2 p, vec4 box, float radius) {
  vec2 half_ = box.zw * .5;
  vec2 d = abs(p - box.xy - half_) - half_ + radius;
  return length(max(d, 0.)) + min(max(d.x, d.y), 0.) - radius;
}

// Capsules that touch flow into one, like drops. The gaps of the header keep them apart.
float merged(float a, float b) {
  float h = max(9. - abs(a - b), 0.) / 9.;
  return min(a, b) - h * h * 2.25;
}

// The distance to the nearest pane, less than 0 inside it, with its kind and its red.
vec3 nearest(vec2 p) {
  float caps = 1e4, others = 1e4, red = 0., kind = 1.;
  for (int i = 0; i < ${mostPanes}; i++) {
    if (i >= count) break;
    float d = roundedBox(p, panes[i], looks[i].x);
    if (looks[i].y < .5) {
      if (d < caps) red = looks[i].z;
      caps = merged(caps, d);
    } else if (d < others) {
      others = d;
      kind = looks[i].y;
    }
  }
  return caps < others ? vec3(caps, 0., red) : vec3(others, kind, 0.);
}

float luminance(vec3 c) {
  return dot(pow(max(c, 0.), vec3(2.2)), vec3(.2126, .7152, .0722));
}

vec3 readable(vec3 c, float most) {
  if (isLight < .5) return c * pow(most / (luminance(c) + most), 1. / 2.2);
  float dark = 1. - luminance(c), limit = most * 1.5;
  return 1. - (1. - c) * pow(limit / (dark + limit), .75);
}

float mostLight(float kind) {
  if (kind < .5) return mix(.1, .05, tint);
  if (kind < 1.5) return mix(.073, .028, tint);
  if (kind < 2.5) return mix(.043, .012, tint);
  return mix(.075, .03, tint);
}

vec2 slopeAt(vec2 p) {
  vec2 e = vec2(1., 0.);
  vec2 slope = vec2(nearest(p + e.xy).x - nearest(p - e.xy).x,
    nearest(p + e.yx).x - nearest(p - e.yx).x);
  return slope / (length(slope) + 1e-4);
}

// The wave of a click runs outwards and fades.
vec2 rippleAt(vec2 p) {
  if (ripple.z > 1.6) return vec2(0.);
  vec2 away = p - ripple.xy;
  float far = length(away) + .01, front = far - ripple.z * 620.;
  return away / far * sin(front * .045) * exp(-abs(front) / 70.) * 9. * exp(-ripple.z * 2.6);
}

vec3 glassAt(vec2 p, vec3 pane, vec2 slope, vec2 wave, float rim) {
  bool isCap = pane.y < .5;
  float lens = 1. - sqrt(max(1. - rim * rim, 0.));
  vec2 bent = -slope * lens * (isCap ? 46. : 88.) + wave * 1.4;
  float frost = isCap ? mix(12., 2., rim) : mix(mix(20., 54., tint), 2.5, rim);
  // Red bends less than blue, as in a prism.
  vec3 seen = vec3(wallpaper(p + bent * .9, frost).r, wallpaper(p + bent, frost).g,
    wallpaper(p + bent * 1.1, frost).b);
  vec3 inside = readable(seen * (isLight > .5 ? 1. : 1.25), mostLight(pane.y));
  inside = mix(inside, ground, isCap ? 0. : .12);
  vec3 color = mix(inside, seen * 1.15, rim * rim * .5);
  vec3 red = isLight > .5 ? vec3(1., .8, .78) : vec3(.62, .1, .12);
  return mix(color, red, pane.z * .42 * (1. - rim * .5));
}

float shine(vec2 p, vec2 slope, float d, out float edge) {
  vec2 light = vec2(-.552, -.834);
  float side = abs(dot(slope, light));
  float near = pointer.z * exp(-length(p - pointer.xy) / 150.);
  edge = smoothstep(2.4, .3, -d);
  return edge * (.1 + .72 * side * side * side + near * .65)
    + exp(d / 5.) * (.05 + .12 * max(dot(slope, light), 0.) + near * .14) + near * .035;
}

void main() {
  vec2 p = vec2(gl_FragCoord.x, high - gl_FragCoord.y) / ratio + origin;
  vec2 wave = rippleAt(p);
  vec3 pane = nearest(p);
  float shade = exp(-max(nearest(p - vec2(0., 7.)).x, 0.) / 13.) * (isLight > .5 ? .2 : .36);
  vec3 color = isOver > .5 ? vec3(0.) : wallpaper(p + wave, 1.6) * (1. - shade);
  float alpha = isOver > .5 ? shade : 1.;
  if (pane.x < 1.) {
    vec2 slope = slopeAt(p);
    float rim = clamp(1. + pane.x / (pane.y < .5 ? 13. : 24.), 0., 1.), edge;
    float glow = shine(p, slope, pane.x, edge);
    vec3 glass = glassAt(p, pane, slope, wave, rim) + glow;
    float inside = smoothstep(.7, -.7, pane.x);
    color = mix(color, glass, inside);
    // The text under a pane that floats shows a little, through the blur of CSS.
    if (isOver > .5) alpha = mix(alpha, mix(.6, .97, max(rim, edge)), inside);
  }
  gl_FragColor = vec4(clamp(color, 0., 1.) * alpha, alpha);
}`
