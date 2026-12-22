import thin from "./fonts/cell-mono-100.woff?url&no-inline";
import light from "./fonts/cell-mono-300.woff?url&no-inline";
import regular from "./fonts/cell-mono-400.woff?url&no-inline";
import license from "./fonts/OFL.txt?url&no-inline";

/** The weights each kind of page starts with, which it loads ahead of its styles. */
export const landingFonts = [thin, light, regular];
export const docsFonts = [thin, regular];

/** The font's license, which has to travel with it. */
export const fontLicense = license;
