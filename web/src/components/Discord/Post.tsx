import { Suspense, lazy } from "react";
import { cm } from "../../utils/tailwindMerge";
import type { DiscordArticleProps } from "./Article";
import { Image } from "./Image";

const Article = lazy(() => import("./Article"));

export type DiscordPostProps = {
  avatar: string;
} & DiscordArticleProps;
export function Post(props: DiscordPostProps) {
  const { avatar, ...rest } = props;

  return (
    <div className="flex min-w-0 gap-3 [overflow-wrap:anywhere]">
      <Image url={avatar} size="avatar" />
      <div className="min-w-0 flex-1">
        <div className="mb-2 flex flex-wrap gap-2 items-center">
          <span className="inline-flex min-w-0 gap-1 items-center">
            <span className="text-[#F2F3F5] font-medium">{rest.mainTitle}</span>
            <span
              className={cm(
                "shrink-0 px-1 rounded-[3px] text-[10px] text-white bg-[#5865F2]"
              )}
            >
              機器人
            </span>
          </span>
          <span className="text-[12px] font-medium text-[#949BA4]">
            {new Date().toLocaleTimeString("zh-TW", { hour: "2-digit", minute: "2-digit" })}
          </span>
        </div>
        <Suspense fallback={<span>Loading...</span>}>
          <Article {...rest} />
        </Suspense>
      </div>
    </div>
  );
}

export default Post;
