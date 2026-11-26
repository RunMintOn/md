import { render } from "pele";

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
  return resolve(svg).replace(/--[\w-]+:[^;"<>]+;?/g, "");
};
