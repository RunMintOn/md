import { render } from "pele";

globalThis.renderDiagram = (source, dark) => {
  const { svg } = render(source, { responsive: false, fontFamily: "Helvetica, PingFang SC, sans-serif" });
  // AppKit draws SVG, but does not resolve CSS custom properties.
  const props = new Map([...svg.matchAll(/(--[\w-]+):([^;"<>]+)/g)].map(([, key, value]) => [key, value]));
  if (dark) {
    for (const [key, value] of Object.entries({
      bg: "#232426", fg: "#ecedef", muted: "#a8aab0", line: "#c0c3ca",
      surface: "#313337", "surface-alt": "#3e4248", border: "#717783", accent: "#90b0ff",
    })) props.set(`--pele-${key}`, value);
  }
  const resolve = (value, depth = 0) => depth > 12 ? value : value.replace(
    /var\((--[\w-]+)(?:,((?:[^()]|\([^()]*\))*))?\)/g,
    (_, key, fallback) => resolve(props.get(key) ?? fallback ?? "", depth + 1),
  );
  return resolve(svg).replace(/--[\w-]+:[^;"<>]+;?/g, "");
};
