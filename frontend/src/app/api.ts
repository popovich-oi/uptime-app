import axios, { AxiosError, InternalAxiosRequestConfig } from "axios";

export const api = axios.create({ baseURL: "/api/", withCredentials: true, headers: { Accept: "application/json" } });
type RetryConfig = InternalAxiosRequestConfig & { _retried?: boolean };
let refreshPromise: Promise<string> | null = null;
let onRefresh: ((token: string | null) => void) | null = null;
let sessionVersion = 0;

export function setRefreshHandler(handler: ((token: string | null) => void) | null) { onRefresh = handler; }

export function setAccessToken(token: string | null) {
  sessionVersion++;
  if (token) api.defaults.headers.common.Authorization = `Bearer ${token}`;
  else delete api.defaults.headers.common.Authorization;
}

api.interceptors.response.use((response) => {
  if (response.status !== 204 && (typeof response.data !== "object" || response.data === null)) {
    return Promise.reject(new Error("Сервер вернул некорректный ответ"));
  }
  return response;
}, async (cause: AxiosError<{ error?: string }>) => {
  if (axios.isCancel(cause)) return Promise.reject(cause);
  const config = cause.config as RetryConfig | undefined;
  if (cause.response?.status === 401 && config && !config._retried && !/^auth\/(login|register|refresh|logout)(?:\?|$)/.test(config.url?.replace(/^\//, "") ?? "") && api.defaults.headers.common.Authorization) {
    config._retried = true;
    if (!refreshPromise) {
      const version = sessionVersion;
      refreshPromise = api.post<{ access_token: string }>("auth/refresh").then(({ data }) => {
        if (version !== sessionVersion || typeof data.access_token !== "string" || !data.access_token) throw new Error("Сессия изменилась");
        setAccessToken(data.access_token);
        onRefresh?.(data.access_token);
        return data.access_token;
      }).catch((error) => { if (version === sessionVersion) { setAccessToken(null); onRefresh?.(null); } throw error; }).finally(() => { refreshPromise = null; });
    }
    const token = await refreshPromise;
    config.headers.set("Authorization", `Bearer ${token}`);
    return api.request(config);
  }
  const message = cause.response?.data?.error;
  return Promise.reject(new Error(typeof message === "string" && message ? message : cause.response ? `Ошибка сервера (${cause.response.status})` : "Не удалось выполнить запрос"));
});
