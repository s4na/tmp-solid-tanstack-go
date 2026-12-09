import { createSignal, Show } from "solid-js";
import { useMutation, useQueryClient } from "@tanstack/solid-query";
import { useNavigate } from "@tanstack/solid-router";
import { request } from "../../lib/http";

export function Login() {
  const [id, setId] = createSignal("");
  const [password, setPassword] = createSignal("");
  const queryClient = useQueryClient();
  const navigate = useNavigate();
  const login = useMutation(() => ({
    mutationFn: (credentials: { id: string; password: string }) =>
      request<{ authenticated: boolean }>("/api/auth/login", {
        method: "POST",
        body: JSON.stringify(credentials),
      }),
    onSuccess: () => {
      setPassword("");
      queryClient.setQueryData(["session"], { authenticated: true });
      void navigate({ to: "/posts" });
    },
  }));
  return (
    <section>
      <div class="eyebrow">ADMIN</div>
      <h1>管理者ログイン</h1>
      <p class="subtitle">記事の作成・編集にはログインが必要です。</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          login.mutate({ id: id(), password: password() });
        }}
      >
        <label for="admin-id">ID</label>
        <input
          id="admin-id"
          autocomplete="username"
          value={id()}
          onInput={(e) => setId(e.currentTarget.value)}
          required
        />
        <label for="admin-password">パスワード</label>
        <input
          id="admin-password"
          type="password"
          autocomplete="current-password"
          value={password()}
          onInput={(e) => setPassword(e.currentTarget.value)}
          required
        />
        <Show when={login.isError}>
          <p class="error">
            ログインできませんでした。ID とパスワードを確認してください。
          </p>
        </Show>
        <button
          class="primary"
          disabled={login.isPending || !id() || !password()}
        >
          {login.isPending ? "ログイン中…" : "ログイン"}
        </button>
      </form>
    </section>
  );
}
