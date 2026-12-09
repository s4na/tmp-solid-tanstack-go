import { useQuery } from "@tanstack/solid-query";
import { request } from "../../lib/http";

export function useSession() {
  return useQuery(() => ({
    queryKey: ["session"],
    queryFn: () => request<{ authenticated: boolean }>("/api/auth/session"),
    retry: false,
  }));
}
