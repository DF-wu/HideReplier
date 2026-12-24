import { FormEvent, useState } from "react";
import { ArrowPathIcon, PaperAirplaneIcon } from "@heroicons/react/24/outline";
import { Content, messageLimit, nameLimit } from "../types";
import type { DiscordTarget } from "../services/api";
import { ImageInput } from "./ImageInput";

type FormProps = {
  post: Content;
  options: DiscordTarget[];
  loading: boolean;
  reload: () => void;
  sending: boolean;
  onChange: (change: Partial<Content>) => void;
  onConfirm: (post: Content) => void;
};

const media = [
  ["avatar_url", "頭像連結"],
  ["thumbnail", "小圖連結"],
  ["imgUrl", "圖片連結"],
] as const;

export function Form({ post, options, loading, reload, sending, onChange, onConfirm }: FormProps) {
  const [errors, setErrors] = useState<Partial<Record<keyof Content, string>>>({});
  function update(name: keyof Content, value: string) {
    if (errors[name]) setErrors({ ...errors, [name]: undefined });
    onChange({ [name]: value });
  }

  function confirm(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (sending || !options.length) return;
    const result = Content.safeParse(post);
    if (result.success) {
      setErrors({});
      onConfirm(result.data);
      return;
    }
    const fields = result.error.flatten().fieldErrors;
    setErrors(Object.fromEntries(Object.entries(fields).map(([key, values]) => [key, values[0]])));
    event.currentTarget.querySelector<HTMLElement>(`[name="${String(result.error.issues[0].path[0])}"]`)?.focus();
  }

  return (
    <form onSubmit={confirm} noValidate autoComplete="off">
      <fieldset disabled={sending} className="grid min-w-0 gap-4">
        <div>
          <label htmlFor="targetId">發送頻道</label>
          <div className="flex gap-2">
            <select className="control" id="targetId" name="targetId" value={post.targetId}
              onChange={(e) => update("targetId", e.target.value)} disabled={!options.length} required>
              {!post.targetId && (
                <option value="" disabled>
                  {loading ? "載入中…" : options.length ? "請重新選擇頻道" : "無法取得發送頻道"}
                </option>
              )}
              {options.map(({ id, label }) => <option key={id} value={id}>{label}</option>)}
            </select>
            {!options.length && !loading && (
              <button type="button" className="flex shrink-0 items-center gap-1 text-sm text-teal-300" onClick={reload}>
                <ArrowPathIcon className="h-4 w-4" />重新載入
              </button>
            )}
          </div>
        </div>
        <div className="flex gap-4">
          <div className="min-w-0 flex-1">
            <label htmlFor="username">機器人名稱</label>
            <input className="control" id="username" name="username" required maxLength={nameLimit}
              value={post.username} onChange={(e) => update("username", e.target.value)}
              aria-invalid={!!errors.username} />
            {errors.username && <p role="alert">{errors.username}</p>}
          </div>
          <div>
            <label htmlFor="color">裝飾色</label>
            <input id="color" className="control cursor-pointer p-1" name="color" type="color"
              value={post.color} onChange={(e) => update("color", e.target.value)} />
          </div>
        </div>
        <div>
          <div className="flex justify-between">
            <label htmlFor="content">內容文字</label>
            <span className="text-sm tabular-nums text-zinc-400">{post.content.length} / {messageLimit}</span>
          </div>
          <textarea className="control min-h-32" id="content" name="content" rows={5} required
            placeholder="寫下你的訊息…" value={post.content} maxLength={messageLimit}
            onChange={(e) => update("content", e.target.value)} aria-invalid={!!errors.content} />
          {errors.content && <p role="alert">{errors.content}</p>}
        </div>
        {media.map(([name, label]) => (
          <ImageInput key={name} name={name} label={label} value={post[name]} error={errors[name]}
            onChange={(url) => update(name, url)} />
        ))}
        <button type="submit" disabled={!post.targetId || sending} className="primary mt-1">
          <PaperAirplaneIcon className="h-5 w-5" />{sending ? "發送中…" : "確認發送"}
        </button>
      </fieldset>
    </form>
  );
}
