import { useQuery } from "@tanstack/react-query";
import { useLayoutEffect, useMemo, useRef, useState, type CSSProperties } from "react";
import type { Api } from "../api";
import type { SoulSummary } from "../gen/cestlavie/v1/life_pb";
import { vi } from "../i18n";
import { blit } from "../scene/blit";
import { composePortrait } from "../scene/composePortrait";
import type { IndexedFrame } from "../scene/raster";
import { ConfirmDialog } from "../ui/Notice";
import { landingText } from "./strings";
import { Icon } from "../ui/icons";

function PixelPortrait({ frame, alt, className }: { frame: IndexedFrame; alt?: string; className: string }) {
  const canvas = useRef<HTMLCanvasElement>(null);
  useLayoutEffect(() => {
    if (canvas.current) blit(canvas.current, frame);
  }, [frame]);
  return <canvas ref={canvas} width={48} height={48} className={`pixel-image ${className}`}
    role={alt ? "img" : undefined} aria-label={alt} aria-hidden={alt ? undefined : true} />;
}

const stageText = (stage: string) => landingText.stages[stage] ?? landingText.stages.life;

/** Tiếp tục: one row for each running Soul, with its delete (asked twice) and, when outdated, its restart. */
export function ContinueCards({ souls, busy, max, onResume, onRemove, onRestart }: {
  souls: readonly { soul: SoulSummary; no: number }[]; busy: boolean; max: number;
  onResume: (id: string) => void; onRemove: (id: string) => void; onRestart: (id: string) => void;
}) {
  const wanderer = useMemo(() => composePortrait({ kind: "soul" }), []);
  const [asking, setAsking] = useState("");
  if (souls.length === 0) return null;
  const t = landingText.souls;
  return (
    <section aria-labelledby="landing-continue" className="land-section souls">
      <header className="land-head">
        <h2 id="landing-continue" className="land-title">{landingText.continueTitle}</h2>
        <p className="land-hint">{landingText.continueHint} <span className="souls-count">{t.count(souls.length, max)}</span></p>
      </header>
      <ul className="souls-list">
        {souls.map(({ soul }, i) => {
          const name = soul.name || landingText.soulOrigin(soul.territoryName, soul.birthYear);
          return (
            <li key={soul.lifeId} className="soul-row" data-outdated={soul.outdated || undefined} style={{ "--n": i } as CSSProperties}>
              <PixelPortrait frame={wanderer} className="soul-portrait" />
              <div className="soul-text">
                <p id={`soul-${soul.lifeId}`} className="soul-name">
                  {name}{soul.outdated && <span className="soul-flag">{t.outdated}</span>}{soul.branch && <span className="soul-flag">{t.branch}</span>}
                </p>
                <p className="soul-meta">
                  <span className="soul-life">{landingText.lifeNo(soul.livesLived)}</span>
                  <span>{stageText(soul.stage)}</span>
                </p>
                <p className="soul-born">{landingText.bornAt(soul.birthYear, soul.territoryName)}</p>
                {soul.outdated && <p className="soul-born">{t.outdatedNote}</p>}
              </div>
              {asking === soul.lifeId && (
                <ConfirmDialog title={t.removeTitle(name)} confirm={t.remove} busy={busy}
                  onCancel={() => setAsking("")} onConfirm={() => { setAsking(""); onRemove(soul.lifeId); }}>
                  {t.removeBody}
                </ConfirmDialog>
              )}
              <div className="soul-actions">
                {soul.outdated ? (
                  <button type="button" className="btn btn-primary" disabled={busy} title={t.restartNote}
                    aria-describedby={`soul-${soul.lifeId}`} onClick={() => onRestart(soul.lifeId)}><Icon name="restart" />{t.restart}</button>
                ) : (
                  <button type="button" className="btn btn-primary" disabled={busy}
                    aria-describedby={`soul-${soul.lifeId}`} onClick={() => onResume(soul.lifeId)}><Icon name="resume" />{vi.cycle.continue}</button>
                )}
                <button type="button" className="btn btn-ghost soul-remove" disabled={busy}
                  aria-describedby={`soul-${soul.lifeId}`} onClick={() => setAsking(soul.lifeId)}><Icon name="remove" />{t.remove}</button>
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
}

/** Kệ Kiếp: the portraits of past Lives standing on a lacquer shelf, linking to the Chronicle. */
export function LifeShelf({ api, onChronicle }: { api: Api; onChronicle: () => void }) {
  const chronicle = useQuery({ queryKey: ["chronicle"], queryFn: () => api.getChronicle({}), retry: false });
  const lives = useMemo(() => (chronicle.data?.souls ?? []).flatMap((soul) => soul.lives).slice(-12), [chronicle.data]);
  const frames = useMemo(() => lives.map((life) => life.identity
    ? composePortrait({ kind: "life", sex: life.identity.sex, age: life.age })
    : composePortrait({ kind: "soul" })), [lives]);
  return (
    <section aria-labelledby="landing-shelf" className="land-section">
      <header className="land-head land-head-row">
        <div>
          <h2 id="landing-shelf" className="land-title">{landingText.shelf.title}</h2>
          <p className="land-hint">{landingText.shelf.hint}</p>
        </div>
        <button type="button" className="btn btn-outline" onClick={onChronicle}><Icon name="chronicle" />{vi.chronicle.title}</button>
      </header>
      <div className="shelf">
        {lives.length === 0 ? (
          <p className="shelf-empty">{landingText.shelf.empty}</p>
        ) : (
          <ul className="shelf-row">
            {lives.map((life, i) => (
              <li key={`${life.no}-${life.birthYear}-${i}`} className="shelf-item">
                <PixelPortrait frame={frames[i]!} className="shelf-portrait" alt={landingText.shelf.portrait(life.no, life.birthYear)} />
                <span className="shelf-caption" aria-hidden="true">{landingText.shelf.caption(life.birthYear)}</span>
              </li>
            ))}
          </ul>
        )}
        <div className="shelf-board" aria-hidden="true" />
      </div>
    </section>
  );
}
