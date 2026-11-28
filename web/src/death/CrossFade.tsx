import { useEffect, useState, type ReactNode } from "react";

/** Shows `children` and, when `id` changes, dissolves the previous content into the new one. */
export function CrossFade({ id, children }: { id: string; children: ReactNode }) {
  const [state, setState] = useState<{ id: string; node: ReactNode; prev?: { id: string; node: ReactNode } }>({ id, node: children });
  if (state.id !== id) setState({ id, node: children, prev: { id: state.id, node: state.node } });
  const leaving = state.prev !== undefined;
  useEffect(() => {
    if (!leaving) return;
    const timer = setTimeout(() => setState((s) => (s.prev ? { id: s.id, node: s.node } : s)), 700);
    return () => clearTimeout(timer);
  }, [leaving, state.id]);
  return (
    <div className="grid w-full">
      {state.prev && (
        <div key={state.prev.id} className="death-layer death-out" aria-hidden="true" inert>{state.prev.node}</div>
      )}
      <div key={state.id} className="death-layer death-in">{state.node}</div>
    </div>
  );
}
