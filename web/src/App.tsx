import { useRef, useState } from "react";
import { useQuery } from "@tanstack/react-query";
import { EyeIcon, PaperAirplaneIcon, PencilSquareIcon } from "@heroicons/react/24/outline";
import { Form } from "./components/Form";
import { NavLink } from "./components/NavLink";
import Post from "./components/Discord/Post";
import { Content, validMedia } from "./types";
import { getDiscordTargets, Notice, sendPost } from "./services/api";

const version = import.meta.env.VITE_BOT_VERSION || "dev";
const initialDraft: Content = {
  username: "預設機器人:)",
  content: "",
  color: "#5ad6ba",
  avatar_url: "",
  imgUrl: "",
  thumbnail: "",
  targetId: "",
};

function mediaUrl(raw: string) {
  const url = raw.trim();
  return validMedia(url) ? url : "";
}

function Preview({ post }: { post: Content }) {
  return (
    <Post
      avatar={mediaUrl(post.avatar_url) || "/icon.png"}
      topTitle={`匿名機器人v${version}（點我去發文）`}
      mainTitle={post.username.trim()}
      trimColor={post.color}
      content={post.content}
      smallImage={mediaUrl(post.thumbnail)}
      largeImage={mediaUrl(post.imgUrl)}
      embeded={[{ field: "流水號", value: "XXXX" }]}
    />
  );
}

export default function App() {
  const [draft, setDraft] = useState(initialDraft);
  const [pending, setPending] = useState<Content>();
  const [sending, setSending] = useState(false);
  const [notice, setNotice] = useState<Notice>();
  const confirmation = useRef<HTMLDialogElement>(null);
  const targets = useQuery(["targets"], getDiscordTargets, {
    retry: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });

  const options = targets.isSuccess && !targets.isFetching ? targets.data : [];
  const selected = draft.targetId
    ? options.find((target) => target.id === draft.targetId)
    : options.find((target) => target.default) ?? options[0];
  const post = { ...draft, targetId: selected?.id ?? "" };

  async function submit() {
    const dialog = confirmation.current;
    if (!pending || !dialog?.open || sending) return;
    dialog.close();
    setSending(true);
    const result = await sendPost(pending);
    setSending(false);
    setNotice(result);
    if (result.kind !== "error") {
      setDraft({ ...draft, content: "", thumbnail: "", imgUrl: "" });
    } else if (result.refreshTargets) {
      // Do not silently switch to a different default after a stale selection.
      setDraft({ ...draft, targetId: pending.targetId });
      void targets.refetch();
    }
  }

  return (
    <>
      <header className="border-b border-zinc-700">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-between gap-3 px-5 py-4 sm:px-8">
          <div className="flex items-center gap-3">
            <img src="/icon.png" alt="" className="h-9 w-9 rounded-full" />
            <span className="text-xl font-bold">HideReplier</span>
          </div>
          <nav className="flex gap-4 text-sm">
            <NavLink target="_blank" text="使用說明" link="https://github.com/DF-wu/HideReplier#如何使用" />
            <NavLink target="_blank" text="GitHub" link="https://github.com/DF-wu/HideReplier" />
          </nav>
        </div>
      </header>
      <main className="mx-auto max-w-6xl px-5 py-6 sm:px-8 sm:py-10">
        <h1 className="mb-7 text-2xl font-bold sm:text-3xl">匿名回覆機器人</h1>
        <div className="grid items-start gap-8 md:grid-cols-2 lg:gap-14">
          <section className="min-w-0">
            <h2><PencilSquareIcon />編輯訊息</h2>
            <Form
              post={post}
              options={options}
              loading={targets.isFetching}
              reload={() => void targets.refetch()}
              sending={sending}
              onChange={(change) => {
                setDraft({ ...draft, ...change });
                setNotice(undefined);
              }}
              onConfirm={(value) => {
                if (!selected || sending) return;
                setPending({ ...value, avatar_url: value.avatar_url || new URL("/icon.png", location.origin).href });
                confirmation.current?.showModal();
              }}
            />
            {notice && (
              <p role="status" className={`mt-3 text-sm notice-${notice.kind}`}>{notice.text}</p>
            )}
          </section>
          <section className="min-w-0 md:sticky md:top-6">
            <h2><EyeIcon />Discord 預覽</h2>
            <div className="rounded-lg bg-[#313338] p-4 sm:p-5">
              <Preview post={post} />
            </div>
          </section>
        </div>
      </main>
      <dialog ref={confirmation} aria-labelledby="confirm-title" onClose={() => setPending(undefined)}>
        <h2 id="confirm-title">確認發送至 {selected?.label}</h2>
        {pending && <Preview post={pending} />}
        <p className="my-4 text-sm text-zinc-300">訊息會公開在 Discord 頻道與歷史紀錄中。</p>
        <div className="flex justify-end gap-3">
          <button type="button" className="px-4" onClick={() => confirmation.current?.close()}>取消</button>
          <button type="button" className="primary" onClick={() => void submit()}>
            <PaperAirplaneIcon className="h-5 w-5" />送出
          </button>
        </div>
      </dialog>
    </>
  );
}
