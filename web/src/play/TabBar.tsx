import { Icon, type IconName } from "../ui/icons";
import { play } from "./strings";

export type Tab = { id: string; label: string; icon?: IconName };

/** The sticky bottom tab bar of the mobile layout (hidden from 1024 px, where the columns show everything). */
export function TabBar({ tabs, active, onSelect }: { tabs: Tab[]; active: string; onSelect: (id: string) => void }) {
  return (
    <nav aria-label={play.tabsLabel} className="tab-bar fixed inset-x-0 bottom-0 z-30 lg:hidden">
      <div role="tablist" aria-label={play.tabsLabel} className="mx-auto grid max-w-xl"
        style={{ gridTemplateColumns: `repeat(${tabs.length}, minmax(0, 1fr))` }}>
        {tabs.map((tab) => (
          <button key={tab.id} type="button" role="tab" className="tab-btn w-full px-1" aria-selected={tab.id === active}
            onClick={() => onSelect(tab.id)}>
            {tab.icon && <span className="tab-mark" aria-hidden="true"><Icon name={tab.icon} className="tab-icon" /></span>}
            <span className="tab-label">{tab.label}</span>
          </button>
        ))}
      </div>
    </nav>
  );
}
