import { useAuth } from "~/composables/useAuth";
import type { Role } from "~/types/api";

const ROLE_PERMISSIONS: Record<Role, ReadonlySet<string>> = {
  director: new Set([
    "users:manage",
    "sites:read",
    "sites:write",
    "bookings:read",
    "bookings:write",
    "proposals:write",
    "proofs:write",
    "proofs:approve",
    "billing:read",
    "billing:pay",
  ]),
  sales: new Set([
    "sites:read",
    "bookings:read",
    "bookings:write",
    "proposals:write",
  ]),
  operations: new Set(["sites:read", "sites:write", "proofs:approve"]),
  field_crew: new Set(["sites:read", "proofs:write"]),
};

export default defineNuxtRouteMiddleware((to) => {
  if (import.meta.server) {
    return;
  }

  const required = to.meta.permissions;
  const perms = Array.isArray(required)
    ? required
    : typeof required === "string"
      ? [required]
      : [];

  if (perms.length === 0) {
    return;
  }

  const { user } = useAuth();
  if (!user.value) {
    return navigateTo("/login");
  }

  const granted = ROLE_PERMISSIONS[user.value.role];
  const allowed = perms.every((p) => granted?.has(p));
  if (!allowed) {
    return abortNavigation(
      createError({
        statusCode: 403,
        statusMessage: "Forbidden",
        message: "You do not have permission to access this screen.",
      }),
    );
  }
});
