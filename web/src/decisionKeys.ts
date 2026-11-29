import type { KeyboardEvent } from "react";

// Every option of a card gets a number key (a card can offer up to six or more).
const choiceKeys = ["1", "2", "3", "4", "5", "6", "7", "8", "9"];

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
