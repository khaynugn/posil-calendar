// Lucide 아이콘(여러 도형)을 경로 하나(d)로 바꾼다. posil-calendar 의 Icon.svelte 가 path 하나만 그리기 때문이다.
// 사용: node scripts/lucide-paths.cjs <lucide-react 또는 lucide 패키지 폴더> calendar-days clock ...  -> JSON { 이름: d }
// 결과의 d 를 src/lib/ui/icons.ts 에 붙인다. 이 앱은 Lucide 를 의존성으로 두지 않는다.
const fs = require('fs');
const path = require('path');
const [root, ...names] = process.argv.slice(2);
const n = (v) => Number(v);
function toPath([tag, a]) {
  switch (tag) {
    case 'path': {
      // 조각을 이어 붙이면 맨 앞의 소문자 m 이 앞 조각 끝점 기준 상대 이동이 되므로 절대 이동(M)으로 바꾼다.
      // m 뒤에 이어지는 좌표 쌍은 상대 선(l)이었으므로 l 을 붙여 그대로 둔다.
      const m = a.d.match(/^m\s*(-?[\d.]+)[\s,]*(-?[\d.]+)\s*(.*)$/s);
      if (!m) return a.d;
      return `M${m[1]} ${m[2]}` + (/^[-\d.]/.test(m[3]) ? 'l' : '') + m[3];
    }
    case 'line': return `M${a.x1} ${a.y1}L${a.x2} ${a.y2}`;
    case 'polyline': case 'polygon': {
      const p = a.points.trim().split(/[\s,]+/);
      let d = `M${p[0]} ${p[1]}`;
      for (let i = 2; i < p.length; i += 2) d += `L${p[i]} ${p[i + 1]}`;
      return tag === 'polygon' ? d + 'Z' : d;
    }
    case 'circle': {
      const [cx, cy, r] = [n(a.cx), n(a.cy), n(a.r)];
      return `M${cx - r} ${cy}a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0`;
    }
    case 'ellipse': {
      const [cx, cy, rx, ry] = [n(a.cx), n(a.cy), n(a.rx), n(a.ry)];
      return `M${cx - rx} ${cy}a${rx} ${ry} 0 1 0 ${2 * rx} 0a${rx} ${ry} 0 1 0 ${-2 * rx} 0`;
    }
    case 'rect': {
      const [x, y, w, h] = [n(a.x ?? 0), n(a.y ?? 0), n(a.width), n(a.height)];
      const r = Math.min(n(a.rx ?? a.ry ?? 0), w / 2, h / 2);
      if (!r) return `M${x} ${y}h${w}v${h}h${-w}Z`;
      return `M${x + r} ${y}h${w - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${h - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${-(w - 2 * r)}a${r} ${r} 0 0 1 ${-r} ${-r}v${-(h - 2 * r)}a${r} ${r} 0 0 1 ${r} ${-r}Z`;
    }
    default: throw new Error('모르는 도형 ' + tag);
  }
}
const out = {};
for (const name of names) {
  const src = fs.readFileSync(path.join(root, 'dist/esm/icons', name + '.mjs'), 'utf8');
  // 예전 판은 `const __iconNode = [...]`, 새 판(1.x)은 `const __iconData = { name, size, node: [...] }` 로 도형 목록을 둔다.
  const old = src.match(/const __iconNode = ([\s\S]*?);\s*const /);
  const nodes = old ? Function(`return ${old[1]}`)() : Function(`return ${src.match(/const __iconData = ([\s\S]*?);\s*__iconData/)[1]}`)().node;
  out[name] = nodes.map(toPath).join('');
}
process.stdout.write(JSON.stringify(out, null, 1));
