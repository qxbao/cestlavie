import type { KeyboardEvent } from "react";

const choiceKeys = ["1", "2", "3", "4"];

export function decisionKey(index: number): string | undefined {
  return choiceKeys[index];
}

export function chooseWithKey(
  event: KeyboardEvent<HTMLElement>,
  choices: readonly { id: string }[],
  disabled: boolean,
  choose: (id: string) => void,
) {
  // Single-character shortcuts are active only when the card has keyboard focus.
  if (disabled || event.defaultPrevented || event.repeat || event.nativeEvent.isComposing ||
      event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return;
  const option = choices[choiceKeys.indexOf(event.key)];
  if (!option) return;
  event.preventDefault();
  choose(option.id);
}
