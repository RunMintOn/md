import { render } from "pele";

// AppKit's SVG renderer ignores where a tspan sits, so a label Pele wrapped
// onto two lines draws them on one baseline and spills out of its node.
// Rewrite every positioned tspan as a text of its own, at the absolute
// coordinates the two offsets add up to.
const splitLabelLines = (svg) => {
  const attributes = (raw) => Object.fromEntries(
    [...raw.matchAll(/([\w:-]+)="([^"]*)"/g)].map(([, key, value]) => [key, value]),
  );
  const number = (value) => (value === undefined ? 0 : parseFloat(value) || 0);
  const without = (raw) => raw.replace(/\s+(?:x|y)="[^"]*"/g, "");
  return svg.replace(/<text\b([^>]*)>((?:\s*<tspan\b[^>]*>[\s\S]*?<\/tspan>)+\s*)<\/text>/g,
    (all, raw, inner) => {
      const base = attributes(raw);
      const spans = [...inner.matchAll(/<tspan\b([^>]*)>([\s\S]*?)<\/tspan>/g)];
      if (!spans.length || spans.some(([, attrs]) => !/\b[xy]="/.test(attrs))) return all;
      const head = without(raw);
      return spans.map(([, attrs, body]) => {
        const own = attributes(attrs);
        const x = number(base.x) + number(own.x);
        const y = number(base.y) + number(own.y);
        return `<text${head}${without(attrs)} x="${x}" y="${y}">${body}</text>`;
      }).join("");
    });
};

globalThis.renderDiagram = (source, dark, accent) => {
  const { svg } = render(source, { responsive: false, fontFamily: "Helvetica, PingFang SC, sans-serif" });
  // AppKit draws SVG, but does not resolve CSS custom properties.
  const props = new Map([...svg.matchAll(/(--[\w-]+):([^;"<>]+)/g)].map(([, key, value]) => [key, value]));
  const palette = dark ? {
    bg: "#191A1D", fg: "#E9E7E2", muted: "#B0AEB0", line: "#ABA7A2",
    surface: "#2A2B2F", "surface-alt": "#33353A", border: "#8A85A0",
  } : {
    bg: "#FFFEFB", fg: "#2B241B", muted: "#6E6353", line: "#78694F",
    surface: "#F5F0E7", "surface-alt": "#EDE5D9", border: "#94856C",
  };
  if (accent) palette.accent = accent;
  for (const [key, value] of Object.entries(palette)) props.set(`--pele-${key}`, value);
  const resolve = (value, depth = 0) => depth > 12 ? value : value.replace(
    /var\((--[\w-]+)(?:,((?:[^()]|\([^()]*\))*))?\)/g,
    (_, key, fallback) => resolve(props.get(key) ?? fallback ?? "", depth + 1),
  );
  return splitLabelLines(resolve(svg)).replace(/--[\w-]+:[^;"<>]+;?/g, "");
};
