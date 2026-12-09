export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { "Content-Type": "application/json", ...init?.headers },
  });
  if (!res.ok)
    throw new Error((await res.text()).trim() || "通信に失敗しました");
  return res.status === 204 ? (undefined as T) : (res.json() as Promise<T>);
}
