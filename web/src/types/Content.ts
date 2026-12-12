import { z } from "zod";

export const nameLimit = 80;
export const messageLimit = 4096;

export function validMedia(value: string) {
  if (!value) return true;
  if (!/^https?:\/\/[^/\\\s]/i.test(value) || /[\s\\]/.test(value)) return false;
  try {
    const url = new URL(value);
    return !url.username && !url.password;
  } catch {
    return false;
  }
}

const media = z.string().trim().refine(validMedia, "請填入不含帳密的 HTTP 或 HTTPS 圖片網址");
export const Content = z.object({
  username: z.string().trim().min(1, "請填寫機器人名稱").max(nameLimit, "名稱不可超過 80 字"),
  content: z.string().max(messageLimit, "內容不可超過 4096 字")
    .refine((value) => !!value.trim(), "請填寫訊息內容"),
  avatar_url: media,
  thumbnail: media,
  imgUrl: media,
  color: z.string().regex(/^#[0-9a-f]{6}$/i, "請選擇顏色"),
  targetId: z.string().min(1, "請選擇發送頻道"),
});

export type Content = z.infer<typeof Content>;
