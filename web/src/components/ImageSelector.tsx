import { Suspense, lazy, useState } from "react";
import { cm } from "../utils/tailwindMerge";
import imageList from "../images.json";

// gif-picker-react is only useful when a Tenor key is configured and the user
// opens that tab, so keep it out of the Form chunk entirely.
const TenorPicker = lazy(() => import("./TenorPicker"));

const imgList: ReadonlyArray<string> = imageList;

export type ImageSelectorTab = "built-in" | "tenor";

type ImageSelectorImplProps = {
  onImageSelected?: (imgUrl: string) => void;
};
function BuiltInSelector(props: ImageSelectorImplProps) {
  return (
    <div className="flex justify-evenly flex-wrap p-2 max-h-80 overflow-auto">
      {imgList.map((img, i) => (
        <button
          key={i}
          type="button"
          aria-label={`圖片 ${i + 1}`}
          onClick={() => props.onImageSelected?.(img)}
          className="hover:bg-zinc-500 p-1 cursor-pointer rounded-sm min-w-[88px] min-h-[88px]"
        >
          <img src={img} loading="lazy" alt="" className="h-20 w-20 object-contain" />
        </button>
      ))}
    </div>
  );
}

function TenorSelector(props: ImageSelectorImplProps) {
  const tenorApiKey = import.meta.env.VITE_TENOR_API_KEY;

  if (!tenorApiKey) {
    return (
      <div className="px-4 py-5 text-sm leading-6 text-zinc-300">
        Tenor 尚未設定
      </div>
    );
  }

  return (
    <div>
      <Suspense
        fallback={
          <div className="px-4 py-5 text-sm leading-6 text-zinc-300">
            Loading Tenor...
          </div>
        }
      >
        <TenorPicker
          tenorApiKey={tenorApiKey}
          onImageSelected={props.onImageSelected}
        />
      </Suspense>
    </div>
  );
}

function getSelector(
  type: ImageSelectorTab,
  onSelected: ImageSelectorImplProps["onImageSelected"]
) {
  switch (type) {
    case "built-in":
      return <BuiltInSelector onImageSelected={onSelected} />;
    case "tenor":
      return <TenorSelector onImageSelected={onSelected} />;
  }
}

const tabs: ReadonlyArray<{
  id: ImageSelectorTab;
  text: string;
}> = [
  {
    id: "built-in",
    text: "內建圖片",
  },
  {
    id: "tenor",
    text: "Tenor",
  },
] as const;
type ImageSelectorTabProps = {
  tab: ImageSelectorTab;
  setTab: (tab: ImageSelectorTab) => void;
};
function ImageSelectorTabs(props: ImageSelectorTabProps) {
  return (
    <div>
      {tabs.map((t) => (
        <button
          key={t.id}
          onClick={() => props.setTab(t.id)}
          className={cm("text-zinc-100 py-0.5 px-2 rounded-t", {
            "bg-zinc-500 text-zinc-50": t.id === props.tab,
            "hover:bg-zinc-600": t.id !== props.tab,
          })}
        >
          {t.text}
        </button>
      ))}
    </div>
  );
}

export type ImageSelectorProps = {
  onImageSelected?: (imgUrl: string) => void;
};
export function ImageSelector(props: ImageSelectorProps) {
  const [tab, setTab] = useState<ImageSelectorTab>("built-in");
  return (
    <div className="bg-zinc-700 rounded border-solid border border-zinc-600 shadow-lg">
      {import.meta.env.VITE_TENOR_API_KEY && <ImageSelectorTabs tab={tab} setTab={setTab} />}
      <div className="max-w-xs">{getSelector(tab, props.onImageSelected)}</div>
    </div>
  );
}
