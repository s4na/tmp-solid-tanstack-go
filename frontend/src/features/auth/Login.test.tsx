import { QueryClient, QueryClientProvider } from "@tanstack/solid-query";
import { fireEvent, render, screen, waitFor } from "@solidjs/testing-library";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { Login } from "./Login";

const navigate = vi.hoisted(() => vi.fn());
vi.mock("@tanstack/solid-router", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@tanstack/solid-router")>()),
  useNavigate: () => navigate,
}));

function mount() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(() => (
    <QueryClientProvider client={client}>
      <Login />
    </QueryClientProvider>
  ));
  return client;
}
async function fillAndSubmit() {
  fireEvent.input(screen.getByLabelText("ID"), { target: { value: "editor" } });
  fireEvent.input(screen.getByLabelText("パスワード"), {
    target: { value: "example-password" },
  });
  const button = screen.getByRole("button", {
    name: "ログイン",
  }) as HTMLButtonElement;
  await waitFor(() => expect(button.disabled).toBe(false));
  fireEvent.click(button);
}

describe("管理者ログイン", () => {
  beforeEach(() => navigate.mockReset());
  it("成功時にセッションを更新し記事一覧に移動する", async () => {
    const fetcher = vi
      .fn()
      .mockResolvedValue(
        new Response(JSON.stringify({ authenticated: true }), { status: 200 }),
      );
    vi.stubGlobal("fetch", fetcher);
    const client = mount();
    await fillAndSubmit();
    await waitFor(() =>
      expect(navigate).toHaveBeenCalledWith({ to: "/posts" }),
    );
    expect(client.getQueryData(["session"])).toEqual({ authenticated: true });
    expect(fetcher).toHaveBeenCalledWith(
      "/api/auth/login",
      expect.objectContaining({
        method: "POST",
        body: JSON.stringify({ id: "editor", password: "example-password" }),
      }),
    );
  });
  it("認証失敗時にエラーを示しログイン状態にしない", async () => {
    vi.stubGlobal(
      "fetch",
      vi
        .fn()
        .mockResolvedValue(
          new Response("invalid credentials", { status: 401 }),
        ),
    );
    const client = mount();
    await fillAndSubmit();
    await screen.findByText(/ログインできませんでした/);
    expect(navigate).not.toHaveBeenCalled();
    expect(client.getQueryData(["session"])).toBeUndefined();
  });
});
