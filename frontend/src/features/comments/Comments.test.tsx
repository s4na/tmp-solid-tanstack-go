import { flush } from "solid-js";
import { QueryClient, QueryClientProvider } from "@tanstack/solid-query";
import { fireEvent, render, screen, waitFor } from "@solidjs/testing-library";
import { beforeEach, describe, expect, it, vi, type Mock } from "vitest";
import { Comments } from "./Comments";

type Item = { id: number; postId: number; body: string; createdAt: string };
const item = (body: string, id = 1): Item => ({
  id,
  postId: 42,
  body,
  createdAt: "2026-01-01T00:00:00Z",
});
const json = (value: unknown, status = 200) =>
  new Response(JSON.stringify(value), {
    status,
    headers: { "Content-Type": "application/json" },
  });
function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (error: Error) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}
function mount() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(() => (
    <QueryClientProvider client={client}>
      <Comments postId="42" />
    </QueryClientProvider>
  ));
  return client;
}
function input(text: string) {
  fireEvent.input(screen.getByLabelText("コメントを追加"), {
    target: { value: text },
  });
  flush();
}

describe("コメント", () => {
  let post: ReturnType<typeof deferred<Response>>;
  let saved: Item[];
  let send: Mock<(url: string, init?: RequestInit) => Promise<Response>>;
  beforeEach(() => {
    post = deferred<Response>();
    saved = [];
    send = vi.fn((_url: string, _init?: RequestInit) => post.promise);
    vi.stubGlobal(
      "fetch",
      vi.fn((url: string, init?: RequestInit) => {
        if (url === "/api/auth/session")
          return Promise.resolve(json({ authenticated: true }));
        if (url === "/api/posts/42/comments" && init?.method === "POST")
          return send(url, init);
        if (url === "/api/posts/42/comments")
          return Promise.resolve(json(saved));
        throw new Error(`unexpected URL: ${url}`);
      }),
    );
  });

  it("送信中は仮のコメントを表示し、成功後はサーバーの結果を表示する", async () => {
    mount();
    await screen.findByLabelText("コメントを追加");
    input("はじめのコメント");
    await waitFor(() =>
      expect(
        (
          screen.getByRole("button", {
            name: "コメントする ↗",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    fireEvent.click(screen.getByRole("button", { name: "コメントする ↗" }));
    await screen.findByRole("button", { name: "送信中…" });
    expect(screen.getByText("はじめのコメント")).toBeTruthy();
    expect(
      (screen.getByLabelText("コメントを追加") as HTMLTextAreaElement).disabled,
    ).toBe(true);
    expect(
      (screen.getByRole("button", { name: "送信中…" }) as HTMLButtonElement)
        .disabled,
    ).toBe(true);
    saved = [item("サーバーに保存されたコメント")];
    post.resolve(json(saved[0], 201));
    await waitFor(() =>
      expect(
        (screen.getByLabelText("コメントを追加") as HTMLTextAreaElement).value,
      ).toBe(""),
    );
    expect(screen.queryByText("はじめのコメント")).toBeNull();
    expect(screen.getAllByText("サーバーに保存されたコメント")).toHaveLength(1);
    expect(screen.queryByRole("button", { name: "送信中…" })).toBeNull();
  });

  it("失敗時は入力を残し、同じ内容の再送は同じ ID を使う", async () => {
    mount();
    await screen.findByLabelText("コメントを追加");
    input("あとで再送");
    await waitFor(() =>
      expect(
        (
          screen.getByRole("button", {
            name: "コメントする ↗",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    fireEvent.click(screen.getByRole("button", { name: "コメントする ↗" }));
    await screen.findByRole("button", { name: "送信中…" });
    post.reject(new Error("offline"));
    await screen.findByRole("alert");
    expect(
      (screen.getByLabelText("コメントを追加") as HTMLTextAreaElement).value,
    ).toBe("あとで再送");
    expect(screen.queryByText("あとで再送")).toBeNull();
    const first = JSON.parse(
      (send.mock.calls[0][1] as RequestInit).body as string,
    );
    post = deferred<Response>();
    fireEvent.click(screen.getByRole("button", { name: "コメントする ↗" }));
    await waitFor(() => expect(send).toHaveBeenCalledTimes(2));
    const second = JSON.parse(
      (send.mock.calls[1][1] as RequestInit).body as string,
    );
    expect(second.requestId).toBe(first.requestId);
    saved = [item("あとで再送")];
    post.resolve(json(saved[0], 201));
    await waitFor(() =>
      expect(
        (screen.getByLabelText("コメントを追加") as HTMLTextAreaElement).value,
      ).toBe(""),
    );
    expect(screen.getAllByText("あとで再送")).toHaveLength(1);
  });

  it("失敗後に内容を変更した場合は別の ID を使う", async () => {
    mount();
    await screen.findByLabelText("コメントを追加");
    input("変更前");
    await waitFor(() =>
      expect(
        (
          screen.getByRole("button", {
            name: "コメントする ↗",
          }) as HTMLButtonElement
        ).disabled,
      ).toBe(false),
    );
    fireEvent.click(screen.getByRole("button", { name: "コメントする ↗" }));
    await screen.findByRole("button", { name: "送信中…" });
    post.reject(new Error("offline"));
    await screen.findByRole("alert");
    const first = JSON.parse(
      (send.mock.calls[0][1] as RequestInit).body as string,
    );
    input("変更後");
    post = deferred<Response>();
    fireEvent.click(screen.getByRole("button", { name: "コメントする ↗" }));
    await waitFor(() => expect(send).toHaveBeenCalledTimes(2));
    const second = JSON.parse(
      (send.mock.calls[1][1] as RequestInit).body as string,
    );
    expect(second.requestId).not.toBe(first.requestId);
    expect(second.body).toBe("変更後");
    saved = [item("変更後")];
    post.resolve(json(saved[0], 201));
    await waitFor(() =>
      expect(
        (screen.getByLabelText("コメントを追加") as HTMLTextAreaElement).value,
      ).toBe(""),
    );
  });

  it("未ログインでもコメントを読めるが投稿フォームは表示されない", async () => {
    saved = [item("公開コメント")];
    vi.stubGlobal(
      "fetch",
      vi.fn((url: string) => {
        if (url === "/api/auth/session")
          return Promise.resolve(json({ authenticated: false }));
        if (url === "/api/posts/42/comments")
          return Promise.resolve(json(saved));
        throw new Error(`unexpected URL: ${url}`);
      }),
    );
    const client = mount();
    await screen.findByText("公開コメント");
    await waitFor(() =>
      expect(client.getQueryData(["session"])).toEqual({
        authenticated: false,
      }),
    );
    expect(screen.queryByLabelText("コメントを追加")).toBeNull();
  });
});
