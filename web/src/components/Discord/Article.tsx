import { HTMLProps, ReactNode } from "react";
import { toHTML } from "discord-markdown";
import reactStringReplace from "react-string-replace";
import { cm } from "../../utils/tailwindMerge";
import { Embeded } from "../../types";
import { Image } from "./Image";
import { Mention } from "./Mention";

export type DiscordArticleProps = {
  trimColor?: string;
  topTitle?: string;
  mainTitle?: string;
  content?: string;
  embeded?: Embeded[];
  smallImage?: string;
  largeImage?: string;
} & Omit<HTMLProps<HTMLDivElement>, "ref">;
export function Article(props: DiscordArticleProps) {
  const {
    trimColor = "#000",
    topTitle,
    mainTitle,
    content,
    embeded,
    smallImage,
    largeImage,
    className,
    ...rest
  } = props;

  const highlighted = highlightMentions(content);

  return (
    <div
      style={{
        borderLeftColor: trimColor,
      }}
      className={cm(
        "text-[#F2F3F5] rounded border-l-4",
        className
      )}
      {...rest}
    >
      <div className="bg-[#2B2D31] text-sm p-3 flex flex-col gap-4 rounded-r">
        <div className="flex flex-row gap-4 justify-between">
          <div className="flex min-w-0 flex-col gap-2">
            {topTitle && <div className="font-semibold">{topTitle}</div>}
            {mainTitle && (
              <div className="font-semibold text-[16px] text-[#09F]">
                {mainTitle}
              </div>
            )}
            {content && (
              <div className="text-[#ccc]">
                {mapMarkdownToElement(highlighted)}
              </div>
            )}
            {embeded && embeded.length > 0 && (
              <div className="flex flex-row gap-2">
                {embeded.map(({ field, value }, i) => (
                  <div
                    key={`${field}-${i}`}
                    className="flex flex-col gap-0.5 flex-grow"
                  >
                    <div className="font-semibold">{field}</div>
                    <div className="text-[#ccc]">{value}</div>
                  </div>
                ))}
              </div>
            )}
          </div>
          <Image url={smallImage} size="small" />
        </div>
        <Image url={largeImage} size="large" />
      </div>
    </div>
  );
}

export default Article;

function mapMarkdownToElement(content: ReactNode[]): ReactNode[] {
  return content.map((c, i) => {
    if (typeof c !== "string") return c;
    const mapped = toHTML(c);
    if (!mapped) return c;
    return (
      <span key={`text-${i}`} dangerouslySetInnerHTML={{ __html: mapped }} />
    );
  });
}

type InputContent = Parameters<typeof reactStringReplace>[0];

const mentionMatcher = /(?<=^|\s)(@here|@everyone)/g;

function highlightMentions(content: InputContent): ReactNode[] {
  if (!content) return [content];
  return reactStringReplace(content, mentionMatcher, (matched, i) => (
    <Mention key={i} content={matched} />
  ));
}
