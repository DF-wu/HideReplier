import { useState } from "react";

type ImageProps = {
  url?: string;
  size: "large" | "small" | "avatar";
};

const sizes = {
  avatar: "h-8 w-8 xs:h-10 xs:w-10 shrink-0 rounded-full object-cover",
  large: "max-h-[300px] max-w-full rounded",
  small: "max-h-20 max-w-[min(35%,80px)] self-start rounded",
};

export function Image({ url, size }: ImageProps) {
  const [failed, setFailed] = useState<string>();
  if (!url) return null;
  if (failed === url && size !== "avatar") {
    return <span className="text-xs text-zinc-400">圖片無法載入</span>;
  }
  return (
    <img className={sizes[size]} src={failed === url ? "/icon.png" : url}
      referrerPolicy="no-referrer" alt={size === "avatar" ? "頭像" : "附圖"}
      onError={() => setFailed(url)} />
  );
}
