import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

export default tseslint.config(
  { ignores: ["src/gen/**", "dist/**"] },
  js.configs.recommended,
  ...tseslint.configs.recommended,
  reactHooks.configs.flat.recommended,
  {
    // Problems are reported through <Notice> and destructive actions are confirmed through <ConfirmDialog>
    // (src/ui/Notice.tsx, docs/ui-design.md "Errors and confirmations"); a bare red line is style debt.
    files: ["src/**/*.tsx"],
    ignores: ["src/ui/Notice.tsx", "src/review/**", "src/**/*.test.tsx"],
    rules: {
      "no-restricted-syntax": ["error", {
        selector: "JSXAttribute[name.name='role'][value.value='alert']",
        message: "Report problems with <Notice> (src/ui/Notice.tsx), not a hand-made role=\"alert\" line.",
      }, {
        selector: "CallExpression[callee.name=/^(alert|confirm)$/]",
        message: "Ask with <ConfirmDialog> and report with <Notice>, never the browser's alert/confirm.",
      }],
    },
  },
);
