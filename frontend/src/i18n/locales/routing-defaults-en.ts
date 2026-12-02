import type { routingDefaultsZh } from "./routing-defaults-zh"

export const routingDefaultsEn: Record<keyof typeof routingDefaultsZh, string> = {
  "routing.defaults.title": "Default model mappings",
  "routing.defaults.description":
    "Discovered models map automatically to the models clients see. Configure provider priorities for shared models; choosing a preferred provider saves automatically.",
  "routing.defaults.count": "{{count}} models",
  "routing.defaults.loading": "Loading default model mappings…",
  "routing.defaults.loadFailed": "Could not load default mappings. Refresh and retry.",
  "routing.defaults.saveFailed":
    "Could not save the preferred provider. Your current setting is kept. Refresh and retry.",
  "routing.defaults.saving": "Saving the preferred provider for {{model}}…",
  "routing.defaults.saved": "Preferred provider for {{model}} saved.",
  "routing.defaults.automatic": "Default mapping",
  "routing.defaults.overridden": "Custom rule override",
  "routing.defaults.target": "Currently using: {{provider}} · {{model}}",
  "routing.defaults.preferLabel": "Preferred provider for {{model}}",
  "routing.defaults.autoSelect": "Choose provider automatically",
  "routing.defaults.providerCount": "{{count}} available providers",
  "routing.defaults.ruleHint": "An enabled custom rule controls this model.",
  "routing.defaults.savedUnavailable": "{{name}} (currently unavailable)",
  "routing.defaults.fallback": "Preferred provider is unavailable; using {{provider}}.",
  "routing.defaults.unavailable":
    "Preferred provider is unavailable. You can restore automatic selection.",
  "routing.defaults.search": "Search default model mappings",
  "routing.defaults.noMatches": "No default models match your search.",
  "routing.defaults.empty":
    "No model catalog yet. Add an available account or sync official models to generate mappings.",
  "routing.defaults.policy":
    "Custom rules take precedence. Default mappings follow provider priorities, skipping unavailable entries. Unranked providers use automatic selection. Accounts within a provider follow creation order.",
  "routing.defaults.preferredMatch": "Preferred provider selected",
  "routing.defaults.enableLabel": "Allow clients to use {{model}}",
  "routing.defaults.disabledBadge": "Off",
  "routing.defaults.disabledHint":
    "Off: hidden from client model lists, and the gateway rejects direct calls.",
  "routing.defaults.toggleFailed":
    "Could not save the model switch. Your current state is kept. Refresh and retry.",
  "routing.defaults.lockedHint":
    "The independent routing mode fixes the provider to {{provider}}. Switch modes to change it.",
  "routing.mode.label": "Routing mode",
  "routing.mode.aggregate": "Model aggregation",
  "routing.mode.independent": "Model independence",
  "routing.mode.aggregateHint":
    "Model aggregation: same-named models from different providers become one client-visible model, and the gateway switches providers by priority.",
  "routing.mode.independentHint":
    "Model independence: every provider's model is its own row and the client-visible ID carries the provider name, such as deepseek-v4.1-flash(WorkBuddy CN); clients pick the provider explicitly.",
  "routing.mode.saving": "Saving routing mode…",
  "routing.mode.saveFailed":
    "Could not save the routing mode. The previous mode stays active; retry.",
}
