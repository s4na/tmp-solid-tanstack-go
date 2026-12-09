import { createSignal, Show } from "solid-js";
import { useMutation, useQueryClient } from "@tanstack/solid-query";
import { Link, useNavigate } from "@tanstack/solid-router";
import { request } from "../../lib/http";
import type { Post, PostInput } from "./types";

export function Editor(props: { post?: Post }) {
  const [title, setTitle] = createSignal(() => props.post?.title ?? "");
  const [body, setBody] = createSignal(() => props.post?.body ?? "");
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const save = useMutation(() => ({
    mutationFn: (value: PostInput) =>
      request<Post>(props.post ? `/api/posts/${props.post.id}` : "/api/posts", {
        method: props.post ? "PUT" : "POST",
        body: JSON.stringify(value),
      }),
    onSuccess: (post) => {
      void queryClient.invalidateQueries({ queryKey: ["posts"] });
      void navigate({ to: "/posts/$id", params: { id: String(post.id) } });
    },
  }));
  return (
    <section>
      <Link to="/posts" class="back">
        ← 記事一覧へ
      </Link>
      <div class="eyebrow">
        {props.post ? "EDIT YOUR STORY" : "WRITE YOUR STORY"}
      </div>
      <h1>{props.post ? "記事を編集" : "新しい記事"}</h1>
      <p class="subtitle">あなたのことばで、自由に書いてみましょう。</p>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          const value = { title: title().trim(), body: body().trim() };
          if (value.title && value.body) save.mutate(value);
        }}
      >
        <label for="title">タイトル</label>
        <input
          id="title"
          value={title()}
          onInput={(e) => setTitle(e.currentTarget.value)}
          placeholder="記事のタイトル"
          maxlength="200"
          required
        />
        <label for="body">本文</label>
        <textarea
          id="body"
          value={body()}
          onInput={(e) => setBody(e.currentTarget.value)}
          placeholder="ここに本文を書きます"
          rows="12"
          required
        />
        <Show when={save.isError}>
          <p class="error">{save.error?.message}</p>
        </Show>
        <button
          class="primary"
          disabled={save.isPending || !title().trim() || !body().trim()}
        >
          {save.isPending ? "保存中…" : "保存する ↗"}
        </button>
      </form>
    </section>
  );
}
