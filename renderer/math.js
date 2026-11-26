import { mathjax } from "mathjax-full/js/mathjax.js";
import { TeX } from "mathjax-full/js/input/tex.js";
import { SVG } from "mathjax-full/js/output/svg.js";
import { liteAdaptor } from "mathjax-full/js/adaptors/liteAdaptor.js";
import { RegisterHTMLHandler } from "mathjax-full/js/handlers/html.js";
import { AllPackages } from "mathjax-full/js/input/tex/AllPackages.js";

const adaptor = liteAdaptor();
RegisterHTMLHandler(adaptor);
const doc = mathjax.document("", {
  InputJax: new TeX({
    packages: AllPackages.filter(name => !["autoload", "require", "html"].includes(name)),
    formatError: (_, error) => { throw error; },
  }),
  OutputJax: new SVG({ fontCache: "none" }),
});

globalThis.renderMath = (source, display, ink) => {
  const svg = adaptor.firstChild(doc.convert(source, { display }));
  const height = parseFloat(adaptor.getAttribute(svg, "height"));
  const depth = -(parseFloat(adaptor.getAttribute(svg, "style")?.match(/vertical-align:\s*([-\d.]+)/)?.[1]) || 0);
  const width = parseFloat(adaptor.getAttribute(svg, "width"));
  adaptor.setAttribute(svg, "width", String(width * 12));
  adaptor.setAttribute(svg, "height", String(height * 12));
  adaptor.removeAttribute(svg, "style");
  const markup = adaptor.outerHTML(svg).replace(/(["'])currentColor\1/g, `$1${ink}$1`);
  return JSON.stringify([markup, width, height, depth]);
};
