<script setup lang="ts">
import type { NuxtError } from "#app";
import type { ApiErrorDetail } from "~/types/api";

const props = defineProps<{ error: NuxtError }>();

const detail = computed<ApiErrorDetail>(() => {
  const status = props.error?.statusCode ?? 500;
  const data = props.error?.data as { error?: ApiErrorDetail } | undefined;
  if (data?.error?.code && data?.error?.message) {
    return data.error;
  }

  switch (status) {
    case 401:
      return {
        code: "unauthorized",
        message: "Your session expired. Sign in to continue.",
      };
    case 403:
      return {
        code: "forbidden",
        message: "Your role does not allow access to this resource.",
      };
    case 404:
      return {
        code: "not_found",
        message: "The requested record was not found.",
      };
    case 409:
      return {
        code: "conflict",
        message:
          "This action conflicts with a current hold, booking, or version.",
      };
    default:
      return {
        code: "internal_error",
        message: "Something went wrong while processing your request.",
      };
  }
});

async function handleRecover() {
  if (detail.value.code === "unauthorized") {
    await clearError({ redirect: "/login" });
    return;
  }
  await clearError({ redirect: "/" });
}
</script>

<template>
  <div
    class="flex min-h-screen items-center justify-center bg-[#f4f6fb] px-4 py-12 text-slate-900"
  >
    <div
      class="w-full max-w-lg rounded-xl border border-slate-200 bg-white p-8 shadow-sm"
    >
      <div class="flex items-center justify-between">
        <span
          class="rounded-full bg-slate-100 px-3 py-1 font-mono text-xs font-medium text-slate-700"
        >
          {{ detail.code }}
        </span>
        <span class="font-mono text-xs text-slate-400"
          >HTTP {{ error.statusCode || 500 }}</span
        >
      </div>

      <h1 class="mt-4 text-xl font-semibold tracking-tight text-slate-900">
        {{ detail.message }}
      </h1>

      <dl
        v-if="detail.fields && Object.keys(detail.fields).length > 0"
        class="mt-4 space-y-1 rounded-lg bg-slate-50 p-3 text-xs"
      >
        <div
          v-for="(msg, field) in detail.fields"
          :key="field"
          class="flex justify-between gap-4"
        >
          <dt class="font-mono text-slate-600">{{ field }}</dt>
          <dd class="text-rose-700">{{ msg }}</dd>
        </div>
      </dl>

      <div class="mt-6 flex items-center gap-3">
        <button
          type="button"
          class="rounded-lg bg-[#3b46a8] px-4 py-2 text-sm font-medium text-white hover:bg-[#2f3885]"
          @click="handleRecover"
        >
          {{
            detail.code === "unauthorized"
              ? "Go to sign in"
              : "Return to dashboard"
          }}
        </button>
      </div>
    </div>
  </div>
</template>
