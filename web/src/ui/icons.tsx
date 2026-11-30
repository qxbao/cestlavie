import type { IconType } from "react-icons";
import {
  LuArrowLeft, LuArrowRight, LuBookOpen, LuBriefcase, LuChartBar, LuChevronDown, LuCircleAlert, LuCircleHelp, LuCoins,
  LuCompass, LuCopy, LuEllipsis, LuFastForward, LuFeather, LuGem, LuGlobe, LuHeartHandshake, LuLandmark, LuLibrary,
  LuLifeBuoy, LuListTodo, LuLogIn, LuLogOut, LuMoon, LuPause, LuPlay, LuRotateCw, LuScrollText, LuSearch,
  LuSettings2, LuShare2, LuShieldCheck, LuSkipForward, LuSparkles, LuSquare, LuStar, LuStore, LuTrash2, LuUser,
  LuHouse, LuUsers, LuUsersRound, LuALargeSmall, LuType, LuWind, LuFootprints, LuScale, LuDices, LuImageDown, LuWallet, LuX, LuTarget, LuCalendarRange, LuRotateCcw, LuKeyboard, LuCheck,
} from "react-icons/lu";

/** The one icon set of the UI (docs/ui-design.md, "Icons"): Lucide line icons through react-icons, named by what
 *  they mean here, so every screen draws the same glyph for the same idea and no second family creeps in. */
export const icons = {
  play: LuPlay, pause: LuPause, nextDecision: LuSkipForward, auto: LuFastForward, stop: LuSquare,
  menu: LuEllipsis, theme: LuMoon, gentle: LuShieldCheck, help: LuLifeBuoy, share: LuShare2, copy: LuCopy,
  signIn: LuLogIn, signOut: LuLogOut, home: LuHouse, souls: LuLibrary, options: LuSettings2, back: LuArrowLeft, next: LuArrowRight,
  remove: LuTrash2, retry: LuRotateCw, close: LuX, alert: LuCircleAlert, question: LuCircleHelp, more: LuChevronDown,
  star: LuStar, search: LuSearch, spend: LuCoins,
  feed: LuScrollText, self: LuUser, family: LuUsers, world: LuGlobe, money: LuWallet, soul: LuSparkles,
  quests: LuListTodo, living: LuGlobe, stats: LuChartBar, path: LuCompass, work: LuBriefcase, legacy: LuGem,
  business: LuStore, imprints: LuFeather, role: LuLandmark, figures: LuHeartHandshake, chronicle: LuBookOpen,
  focus: LuTarget, lifeMap: LuCalendarRange, cohort: LuUsersRound, restart: LuRotateCcw, resume: LuPlay,
  shortcuts: LuKeyboard, check: LuCheck, textSize: LuALargeSmall, legibleFont: LuType, motion: LuWind, cycleMap: LuFootprints, karma: LuScale, lot: LuDices, epitaph: LuImageDown,
} satisfies Record<string, IconType>;

export type IconName = keyof typeof icons;

/** A decorative icon: hidden from screen readers (the button or heading next to it carries the words). */
export function Icon({ name, className = "", filled = false }: { name: IconName; className?: string; filled?: boolean }) {
  const Glyph = icons[name];
  return <Glyph aria-hidden="true" focusable="false" className={`icon ${className}`} fill={filled ? "currentColor" : "none"} />;
}
