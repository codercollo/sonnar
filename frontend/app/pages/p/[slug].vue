<script setup lang="ts">
import type { SharedProposalView } from "~/types/api";
import { ApiClientError } from "~/composables/useApi";
import { formatKes, formatNairobiDate } from "~/utils/format";

definePageMeta({ layout: "public" });

const route = useRoute();
const { request } = useApi();
const slug = String(route.params.slug || "");

const proposal = ref<SharedProposalView | null>(null);
const errorDetail = ref<{ code: string; message: string } | null>(null);
const loading = ref(true);

onMounted(async () => {
  try {
    proposal.value = await request<SharedProposalView>(
      `/shared/${encodeURIComponent(slug)}`,
    );
  } catch (err) {
    errorDetail.value =
      err instanceof ApiClientError
        ? { code: err.code, message: err.message }
        : {
            code: "not_found",
            message: "Proposal link is unavailable or revoked.",
          };
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="space-y-6">
    <div v-if="loading" class="text-sm text-slate-500">Loading proposal…</div>

    <div
      v-else-if="errorDetail || !proposal"
      class="rounded-xl border border-rose-200 bg-rose-50 p-6 text-sm text-rose-800"
    >
      <div class="font-mono text-xs">
        {{ errorDetail?.code || "unavailable" }}
      </div>
      <div class="mt-1">
        {{ errorDetail?.message || "Proposal not found." }}
      </div>
    </div>

    <template v-else>
      <div class="border-b border-slate-200 pb-4">
        <h1 class="text-2xl font-semibold tracking-tight text-slate-900">
          {{ proposal.title }}
        </h1>
        <p
          v-if="proposal.revoked"
          class="mt-1 text-sm font-medium text-rose-700"
        >
          This shared proposal has been revoked.
        </p>
      </div>

      <div class="space-y-4">
        <div
          v-for="line in proposal.lines"
          :key="`${line.face_id}-${line.start_date}`"
          class="rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
        >
          <div class="flex flex-wrap items-baseline justify-between gap-2">
            <div>
              <h2 class="text-base font-semibold text-slate-900">
                {{ line.site_name }} — {{ line.face_code }}
              </h2>
              <p class="text-xs text-slate-500">
                {{ formatNairobiDate(line.start_date) }} →
                {{ formatNairobiDate(line.end_date) }} ({{
                  line.campaign_days
                }}
                days)
              </p>
            </div>
            <div
              class="text-right font-mono text-sm font-semibold text-slate-900"
            >
              {{ formatKes(line.media_rental_kes) }}
            </div>
          </div>

          <dl
            class="mt-4 grid gap-3 border-t border-slate-100 pt-3 text-xs sm:grid-cols-4"
          >
            <div>
              <dt class="text-slate-500">Production + other</dt>
              <dd class="font-mono text-slate-900">
                {{ formatKes(line.production_kes + line.other_charges_kes) }}
              </dd>
            </div>
            <div>
              <dt class="text-slate-500">Impressions</dt>
              <dd class="font-mono text-slate-900">
                {{
                  line.campaign_impressions !== undefined
                    ? line.campaign_impressions.toLocaleString("en-KE")
                    : "Hidden"
                }}
              </dd>
            </div>
            <div>
              <dt class="text-slate-500">Media / Gross CPM</dt>
              <dd class="font-mono text-slate-900">
                {{
                  line.media_cpm_kes !== undefined
                    ? `${formatKes(line.media_cpm_kes)} / ${formatKes(line.gross_cpm_kes ?? 0)}`
                    : "Hidden"
                }}
              </dd>
            </div>
            <div>
              <dt class="text-slate-500">12m approved proofs</dt>
              <dd class="font-mono text-slate-900">
                {{ line.approved_proof_count_12m }}
              </dd>
            </div>
          </dl>
          <p
            v-if="line.impression_source && line.impression_date"
            class="mt-2 text-[11px] text-slate-400"
          >
            Estimate source: {{ line.impression_source }} ({{
              formatNairobiDate(line.impression_date)
            }})
          </p>
        </div>
      </div>
    </template>
  </div>
</template>
