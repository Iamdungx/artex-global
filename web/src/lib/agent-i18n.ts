import { useCallback, useEffect, useMemo, useState } from "react";

import { useTranslations } from "next-intl";

import { api } from "@/lib/api";
import type { Agent } from "@/lib/types";

// The name, description, and prompt variable labels of the default (builtin) agents
// come from DB seed data and exist only in Chinese (builtinAgents in db/db.go, the
// 漏洞复测 agent in server/finding_retests.go). DB values cannot be per-language and
// the seed is ON CONFLICT DO NOTHING, so they never reach already-installed instances
// anyway. The UI therefore looks the translation up by key in the message files (the
// builtinAgents namespace in web/messages/{ko,en,zh,es,ja}.json) and shows the DB value
// when there is no match. User-created agents always use the DB value.

// retester is seeded with builtin=false in the DB (server FindingRetestAgentKey) but
// the system plants it with a fixed key, so it is included as a translation target.
// Agents with builtin=true (goals/planner/mainagent/worker/auto/pentest) are filtered
// out by agent.builtin and do not need to be listed here.
const SYSTEM_SEEDED_AGENT_KEYS = new Set(["retester"]);

function isSystemSeeded(agent: { key: string; builtin?: boolean }): boolean {
  return !!agent.builtin || SYSTEM_SEEDED_AGENT_KEYS.has(agent.key);
}

// reporter is planted by the system but editable in the UI (seedReporterAgent in
// server/orchestration.go), so it is translated only when the DB value matches the
// seed text exactly. Values the user edited are shown as-is.
const EDITABLE_SEEDS: Record<string, { name: string; description: string }> = {
  reporter: {
    name: "보고서 작성",
    description:
      "취약점 상세 보고서 작성: 취약점을 발견하면 자동으로 트리거되어, 증거와 실행 과정을 조회한 뒤 Markdown 보고서를 작성해 해당 취약점에 기록합니다.",
  },
};

// useAgentLabels returns a bundle of helpers that give the default agents' name,
// description, and prompt variable labels in the current language. Every display
// site goes through these helpers to get labels.
export function useAgentLabels() {
  const t = useTranslations("builtinAgents");

  // Callers use these functions as useMemo/useCallback dependencies (conversation group and filter calculations),
  // so build a new bundle only when the language (t) changes. A new object on every render would rerun those calculations each time.
  return useMemo(() => {
    // name returns the translated name for a default agent, otherwise the DB name (agent.name).
    const name = (agent: { key: string; name: string; builtin?: boolean }): string => {
      const translatable = isSystemSeeded(agent) || EDITABLE_SEEDS[agent.key]?.name === agent.name;
      if (translatable && t.has(`${agent.key}.name`)) return t(`${agent.key}.name`);
      return agent.name;
    };

    // description returns the translated description for a default agent, otherwise the
    // DB description (empty string when missing). The caller appends the empty-description fallback text as before.
    const description = (agent: { key: string; description?: string; builtin?: boolean }): string => {
      const translatable = isSystemSeeded(agent) || EDITABLE_SEEDS[agent.key]?.description === agent.description;
      if (translatable && t.has(`${agent.key}.description`)) return t(`${agent.key}.description`);
      return agent.description ?? "";
    };

    // nameByKey is the variant used when only a key is available, without an Agent object (grouping conversation groups, etc.).
    // It takes a lookup (a function returning the agent) and returns the translation when found, otherwise the key.
    const nameByKey = (
      key: string,
      lookup: (key: string) => { key: string; name: string; builtin?: boolean } | undefined,
    ): string => {
      const agent = lookup(key);
      // biome-ignore lint/nursery/useNullishCoalescing: an agent with an empty ("") name must still fall back to showing the key as before, so || is intentional.
      return (agent && name(agent)) || key;
    };

    // varLabel translates a default agent's prompt variable label (e.g. goals' "任务总目标").
    // When missing, the DB label (fallback) is used as-is.
    const varLabel = (agentKey: string, builtin: boolean, varName: string, fallback: string): string => {
      if ((builtin || SYSTEM_SEEDED_AGENT_KEYS.has(agentKey)) && t.has(`${agentKey}.vars.${varName}`)) {
        return t(`${agentKey}.vars.${varName}`);
      }
      return fallback;
    };

    return { name, description, nameByKey, varLabel };
  }, [t]);
}

// The agent list is used in several screens (approval records, etc.) only to map key →
// display name, so fetch it once and share it at module level. On failure, retry on the next call.
let agentListPromise: Promise<Agent[]> | null = null;
function loadAgentList(): Promise<Agent[]> {
  if (!agentListPromise) {
    agentListPromise = api.agents().catch((err) => {
      agentListPromise = null;
      throw err;
    });
  }
  return agentListPromise;
}

// useAgentNameByKey returns a converter for screens that only have a key and no agent
// object (conv_agent_key in approval and intercept records, etc.). Default agents show
// the name in the current language, user agents the DB name, and keys missing from the
// list or not yet loaded are shown as-is.
export function useAgentNameByKey(): (key: string) => string {
  const labels = useAgentLabels();
  const [agents, setAgents] = useState<Map<string, Agent>>(() => new Map());
  useEffect(() => {
    let alive = true;
    loadAgentList()
      .then((list) => {
        if (alive) setAgents(new Map(list.map((a) => [a.key, a])));
      })
      .catch(() => {
        // If the list cannot be fetched, show the key as-is (retry on the next mount).
      });
    return () => {
      alive = false;
    };
  }, []);
  return useCallback((key: string) => labels.nameByKey(key, (k) => agents.get(k)), [labels, agents]);
}
