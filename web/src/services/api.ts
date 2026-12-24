import { z } from "zod";
import type { Content } from "../types";

const endpoint = "/HideBot/discord";
const targetSchema = z.object({
  id: z.string().min(1),
  label: z.string().min(1),
  default: z.boolean().optional(),
});
export type DiscordTarget = z.infer<typeof targetSchema>;

export async function getDiscordTargets() {
  const response = await fetch(endpoint + "/targets", {
    cache: "no-store",
    signal: AbortSignal.timeout(10000),
  });
  if (!response.ok) throw new Error("無法取得發送頻道");
  return z.array(targetSchema).min(1).parse(await response.json());
}

const receipt = z.object({
  serialNumber: z.number().int(),
  historySaved: z.boolean(),
});

export type Notice = {
  kind: "error" | "success" | "warning";
  text: string;
  refreshTargets?: boolean;
};

export async function sendPost(post: Content): Promise<Notice> {
  const unknown: Notice = {
    kind: "error",
    text: "無法確認是否已送達，請先查看 Discord 頻道，避免重複發送。",
  };
  try {
    const response = await fetch(endpoint, {
      body: JSON.stringify(post),
      method: "POST",
      headers: { "Content-Type": "application/json" },
      signal: AbortSignal.timeout(35000),
    });
    if (response.ok) {
      const result = receipt.safeParse(await response.json());
      if (!result.success) return unknown;
      const sent = `已送達 Discord，流水號 #${result.data.serialNumber}。`;
      return result.data.historySaved
        ? { kind: "success", text: sent }
        : { kind: "warning", text: sent + "歷史紀錄未儲存，請勿重送。" };
    }

    switch (response.status) {
      case 400: {
        const error = z.object({ code: z.string() }).safeParse(await response.json());
        if (error.success && error.data.code === "unknown_target") {
          return { kind: "error", text: "發送頻道已變更，請重新選擇。", refreshTargets: true };
        }
        return { kind: "error", text: "請檢查名稱、內容和圖片網址。" };
      }
      case 413:
        return { kind: "error", text: "資料過大，請縮短訊息或圖片網址。" };
      case 429: {
        const delay = Number(response.headers.get("Retry-After"));
        return {
          kind: "error",
          text: delay > 0 && Number.isFinite(delay)
            ? `發送太頻繁，請在 ${Math.ceil(delay)} 秒後再試。`
            : "發送太頻繁，請稍後再試。",
        };
      }
      case 503: {
        const error = z.object({ code: z.literal("store_unavailable") }).safeParse(await response.json());
        return error.success
          ? { kind: "error", text: "服務暫時無法使用，請稍後再試。" }
          : unknown;
      }
      default:
        return unknown;
    }
  } catch {
    // The connection can drop after Discord has already accepted the message.
    return unknown;
  }
}
