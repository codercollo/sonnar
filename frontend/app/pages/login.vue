<script setup lang="ts">
import { ApiClientError } from "~/composables/useApi";
import { useAuth } from "~/composables/useAuth";

definePageMeta({ layout: "auth" });

const route = useRoute();
const { login } = useAuth();

const email = ref("");
const password = ref("");
const submitting = ref(false);
const errorCode = ref<string | null>(null);
const errorMessage = ref<string | null>(null);
const fieldErrors = ref<Record<string, string>>({});

async function onSubmit() {
  errorCode.value = null;
  errorMessage.value = null;
  fieldErrors.value = {};
  submitting.value = true;

  try {
    await login(email.value.trim(), password.value);
    const redirect =
      typeof route.query.redirect === "string" &&
      route.query.redirect.startsWith("/")
        ? route.query.redirect
        : "/";
    await navigateTo(redirect);
  } catch (err) {
    if (err instanceof ApiClientError) {
      errorCode.value = err.code;
      errorMessage.value = err.message;
      fieldErrors.value = err.fields ?? {};
    } else {
      errorCode.value = "network_error";
      errorMessage.value = "Unable to reach the server.";
    }
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div>
    <h1 class="text-xl font-semibold tracking-tight text-slate-900">
      Sign in to Sonnar
    </h1>
    <p class="mt-1 text-sm text-slate-500">
      Inventory, holds, proposals, and proof operations.
    </p>

    <div
      v-if="errorMessage"
      class="mt-4 rounded-lg border border-rose-200 bg-rose-50 px-3.5 py-2.5 text-sm text-rose-800"
    >
      <div class="font-mono text-xs uppercase tracking-wide text-rose-600">
        {{ errorCode }}
      </div>
      <div class="mt-0.5">{{ errorMessage }}</div>
      <ul
        v-if="Object.keys(fieldErrors).length > 0"
        class="mt-1.5 list-disc pl-4 text-xs"
      >
        <li v-for="(msg, field) in fieldErrors" :key="field">
          {{ field }}: {{ msg }}
        </li>
      </ul>
    </div>

    <form class="mt-5 space-y-4" @submit.prevent="onSubmit">
      <div>
        <label class="block text-xs font-medium text-slate-700" for="email"
          >Work email</label
        >
        <input
          id="email"
          v-model="email"
          type="email"
          required
          autocomplete="email"
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        />
      </div>
      <div>
        <label class="block text-xs font-medium text-slate-700" for="password"
          >Password</label
        >
        <input
          id="password"
          v-model="password"
          type="password"
          required
          autocomplete="current-password"
          class="mt-1 w-full rounded-lg border border-slate-300 px-3 py-2 text-sm focus:border-[#3b46a8] focus:outline-none"
        />
      </div>
      <button
        type="submit"
        :disabled="submitting"
        class="w-full rounded-lg bg-[#3b46a8] px-4 py-2.5 text-sm font-medium text-white hover:bg-[#2f3885] disabled:opacity-60"
      >
        {{ submitting ? "Signing in…" : "Sign in" }}
      </button>
    </form>
  </div>
</template>
