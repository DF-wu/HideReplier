import { useState } from "react";
import * as Popover from "@radix-ui/react-popover";
import { PhotoIcon } from "@heroicons/react/24/outline";
import { ImageSelector } from "./ImageSelector";

type ImageInputProps = {
  name: string;
  label: string;
  value: string;
  error?: string;
  onChange: (url: string) => void;
};

export function ImageInput({ name, label, value, error, onChange }: ImageInputProps) {
  const [open, setOpen] = useState(false);
  return (
    <div className="min-w-0">
      <label htmlFor={name}>{label} <span className="text-xs text-zinc-400">選填</span></label>
      <div className="flex gap-2">
        <input name={name} id={name} type="url" placeholder="https://" className="control"
          value={value} aria-invalid={!!error} onChange={(e) => onChange(e.target.value)} />
        <Popover.Root open={open} onOpenChange={setOpen}>
          <Popover.Trigger title={`選擇圖片：${label}`} aria-label={`選擇圖片：${label}`}
            className="rounded-md border border-zinc-600 px-3 text-teal-300 hover:bg-zinc-700">
            <PhotoIcon className="h-5 w-5" />
          </Popover.Trigger>
          <Popover.Portal>
            <Popover.Content align="end" sideOffset={6} collisionPadding={12} aria-label={label}
              className="w-80 max-w-[calc(100vw-24px)] max-h-[var(--radix-popover-content-available-height)] overflow-auto">
              <ImageSelector onImageSelected={(url) => {
                onChange(url);
                setOpen(false);
              }} />
            </Popover.Content>
          </Popover.Portal>
        </Popover.Root>
      </div>
      {error && <p role="alert">{error}</p>}
    </div>
  );
}
