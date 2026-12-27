import type { AuthSessionResponse, UserMe } from "~/types/api";
import { ApiClientError, useApi } from "./useApi";

export function useAuth() {
  const { request, authToken } = useApi();
  const user = useState<UserMe | null>("sonnar.auth.user", () => null);
  const hydrated = useState<boolean>("sonnar.auth.hydrated", () => false);

  async function fetchMe(): Promise<UserMe | null> {
    try {
      const me = await request<UserMe>("/auth/me");
      user.value = me;
      return me;
    } catch (err) {
      if (
        err instanceof ApiClientError &&
        (err.status === 401 || err.status === 403)
      ) {
        user.value = null;
        authToken.value = null;
        return null;
      }
      throw err;
    } finally {
      hydrated.value = true;
    }
  }

  async function login(email: string, password: string): Promise<UserMe> {
    const res = await request<AuthSessionResponse>("/auth/login", {
      method: "POST",
      body: { email, password },
    });
    authToken.value = res.token || null;
    hydrated.value = true;

    const me = await fetchMe();
    if (!me) {
      throw new ApiClientError(401, {
        code: "session_invalid",
        message: "Signed in, but failed to load user profile.",
      });
    }
    return me;
  }
  async function logout(): Promise<void> {
    try {
      await request<void>("/auth/logout", { method: "POST" });
    } finally {
      authToken.value = null;
      user.value = null;
    }
  }

  return { user, authToken, hydrated, fetchMe, login, logout };
}
