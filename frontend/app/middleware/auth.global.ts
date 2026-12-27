import { ApiClientError } from "~/composables/useApi";
import { useAuth } from "~/composables/useAuth";

const PUBLIC_PATHS = new Set([
  "/login",
  "/register",
  "/activate",
  "/forgot-password",
  "/reset-password",
]);

function isPublicRoute(path: string): boolean {
  if (PUBLIC_PATHS.has(path)) {
    return true;
  }
  return path.startsWith("/p/");
}

export default defineNuxtRouteMiddleware(async (to) => {
  if (import.meta.server) {
    return;
  }

  const { user, hydrated, fetchMe } = useAuth();
  const publicRoute = isPublicRoute(to.path);

  if (!hydrated.value) {
    try {
      await fetchMe();
    } catch (err) {
      if (!(err instanceof ApiClientError)) {
        throw err;
      }
    }
  }

  if (!user.value && !publicRoute) {
    return navigateTo({
      path: "/login",
      query: to.fullPath !== "/" ? { redirect: to.fullPath } : undefined,
    });
  }

  if (user.value && to.path === "/login") {
    const redirect =
      typeof to.query.redirect === "string" && to.query.redirect.startsWith("/")
        ? to.query.redirect
        : "/";
    return navigateTo(redirect);
  }
});
