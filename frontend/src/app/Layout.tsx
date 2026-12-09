import { Show } from "solid-js";
import { useMutation, useQueryClient } from "@tanstack/solid-query";
import { Link, Outlet, useNavigate } from "@tanstack/solid-router";
import { request } from "../lib/http";
import { useSession } from "../features/auth/session";

export function Layout() {
  const session = useSession();
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const logout = useMutation(() => ({
    mutationFn: () => request<void>("/api/auth/logout", { method: "POST" }),
    onSuccess: () => {
      queryClient.setQueryData(["session"], { authenticated: false });
      void navigate({ to: "/posts" });
    },
  }));
  return (
    <main>
      <header>
        <Link to="/posts" class="brand">
          NOTE<span> / a small blog</span>
        </Link>
        <nav class="header-actions">
          <Show
            when={session.data?.authenticated}
            fallback={
              <Link to="/login" class="header-link">
                管理者ログイン
              </Link>
            }
          >
            <Link to="/posts/new" class="header-link">
              記事を書く ↗
            </Link>
            <button
              class="header-link logout"
              disabled={logout.isPending}
              onClick={() => logout.mutate()}
            >
              ログアウト
            </button>
          </Show>
        </nav>
      </header>
      <Outlet />
      <footer>
        NOTE <span>— thoughts, collected.</span>
      </footer>
    </main>
  );
}
