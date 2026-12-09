import {
  action,
  createOptimistic,
  createOptimisticStore,
  createSignal,
  Errored,
  For,
  Loading,
  refresh,
  Show,
} from "solid-js";
import { request } from "../../lib/http";
import { useSession } from "../auth/session";
import "./comments.css";

type Comment = { id: number; postId: number; body: string; createdAt: string };

export function Comments(props: { postId: string }) {
  return (
    <section class="comments" aria-label="コメント">
      <h2>コメント</h2>
      <Errored
        fallback={(_error, reset) => (
          <div class="comment-error">
            <p>コメントを読み込めませんでした。</p>
            <button type="button" onClick={reset}>
              再読み込み
            </button>
          </div>
        )}
      >
        <Loading fallback={<p>コメントを読み込み中…</p>}>
          <CommentList postId={props.postId} />
        </Loading>
      </Errored>
    </section>
  );
}

function CommentList(props: { postId: string }) {
  const session = useSession();
  const [body, setBody] = createSignal("");
  const [error, setError] = createSignal("");
  const [saving, setSaving] = createOptimistic(false);
  const [comments, setComments] = createOptimisticStore(
    () => request<Comment[]>(`/api/posts/${props.postId}/comments`),
    [],
  );
  let retry: { id: string; text: string; postId: string } | undefined;
  const submit = action(function* (
    text: string,
    postId: string,
    requestId: string,
  ) {
    setSaving(true);
    setComments((draft) => {
      draft.push({
        id: 0,
        postId: Number(postId),
        body: text,
        createdAt: new Date().toISOString(),
      });
    });
    try {
      yield request<Comment>(`/api/posts/${postId}/comments`, {
        method: "POST",
        body: JSON.stringify({ body: text, requestId }),
      });
      refresh(comments);
      retry = undefined;
      setBody("");
      setError("");
    } catch {
      setError("コメントを送信できませんでした。もう一度お試しください。");
    }
  });
  return (
    <>
      <Show when={comments.length === 0}>
        <p class="comments-empty">まだコメントはありません。</p>
      </Show>
      <ul class="comment-list">
        <For each={comments}>
          {(comment) => (
            <li>
              <div class="comment-meta">
                管理者 <span>·</span>{" "}
                {comment.id === 0
                  ? "送信中…"
                  : new Intl.DateTimeFormat("ja-JP", {
                      year: "numeric",
                      month: "short",
                      day: "numeric",
                    }).format(new Date(comment.createdAt))}
              </div>
              <p>{comment.body}</p>
            </li>
          )}
        </For>
      </ul>
      <Show when={session.data?.authenticated}>
        <form
          class="comment-form"
          onSubmit={(e) => {
            e.preventDefault();
            const text = body().trim();
            if (text && !saving()) {
              setError("");
              if (
                !retry ||
                retry.text !== text ||
                retry.postId !== props.postId
              ) {
                retry = { id: crypto.randomUUID(), text, postId: props.postId };
              }
              void submit(text, props.postId, retry.id);
            }
          }}
        >
          <label for="comment-body">コメントを追加</label>
          <textarea
            id="comment-body"
            rows="3"
            maxlength="2000"
            disabled={saving()}
            value={body()}
            onInput={(e) => setBody(e.currentTarget.value)}
            placeholder="コメントを書く"
            required
          />
          <Show when={error()}>
            <p class="error" role="alert">
              {error()}
            </p>
          </Show>
          <button class="primary" disabled={saving() || !body().trim()}>
            {saving() ? "送信中…" : "コメントする ↗"}
          </button>
        </form>
      </Show>
    </>
  );
}
