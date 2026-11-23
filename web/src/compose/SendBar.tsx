import { RiArrowDownSLine } from "@remixicon/react";
import { type Ref, useState } from "react";
import { Button } from "@/components/button";
import { ButtonGroup } from "@/components/ui/button-group";
import { type PopupMenu, separator } from "@/components/assistant-menu";
import { currentLocale, type T } from "@/shared/i18n";
import { SendLaterDialog } from "./SendLaterDialog";

/** The presets Send later offers at now: tonight at 21:00 while it is before then, tomorrow at 8:00. */
export function presets(now: Date): { key: string; at: Date }[] {
  const [y, m, d] = [now.getFullYear(), now.getMonth(), now.getDate()];
  const tonight = new Date(y, m, d, 21, 0);
  return [
    ...(now < tonight ? [{ key: "compose.send_tonight", at: tonight }] : []),
    { key: "compose.send_tomorrow", at: new Date(y, m, d + 1, 8, 0) },
  ];
}

/**
 * Send's menu and its Send later dialog, for a button anywhere: openAt pops the menu at x, y (the
 * page's CSS pixels) with send now, the presets and Send later…; openDialog opens the dialog for
 * any date and time; dialog is the dialog to render.
 */
export function useSendMenu({
  off,
  onSendNow,
  onSendLater,
  menu,
  t,
}: {
  off: boolean;
  onSendNow(): void;
  onSendLater(at: number): void;
  menu: PopupMenu;
  t: T;
}) {
  const [open, setOpen] = useState(false);
  const [initial, setInitial] = useState(() => new Date());
  const openDialog = () => {
    const next = new Date();
    next.setHours(next.getHours() + 1, 0, 0, 0); // the next whole hour
    setInitial(next);
    setOpen(true);
  };
  const openAt = async (x: number, y: number) => {
    const hm = new Intl.DateTimeFormat(currentLocale(), { hour: "numeric", minute: "2-digit" });
    const ps = presets(new Date());
    const id = await menu(
      [
        { id: "now", label: t("compose.send_now") },
        separator,
        ...ps.map((p, i) => ({ id: `preset:${i}`, label: t(p.key, hm.format(p.at)) })),
        separator,
        { id: "later", label: t("compose.send_later") },
      ],
      x,
      y,
    );
    const preset = id.startsWith("preset:") ? ps[Number(id.slice("preset:".length))] : undefined;
    if (id === "now") onSendNow();
    else if (id === "later") openDialog();
    else if (preset) onSendLater(preset.at.getTime());
  };
  const dialog = (
    <SendLaterDialog
      key={initial.getTime()}
      open={open}
      onOpenChange={setOpen}
      initial={initial}
      off={off}
      onSchedule={onSendLater}
      t={t}
    />
  );
  return { openAt, openDialog, dialog };
}

/**
 * The send button, at the bottom bar's end, split with a native menu: send now, the presets, and
 * Send later…, a dialog for any date and time.
 */
export function SendBar({
  anchor,
  sending,
  frozen,
  anyway = false,
  onSend,
  onSendNow = onSend,
  onSendLater,
  menu,
  t,
}: {
  /** The buttons' box, which the toasts line their right edge up with. */
  anchor?: Ref<HTMLDivElement>;
  sending: boolean;
  /** True while any operation runs: the buttons are inert. */
  frozen: boolean;
  /** Plugins warned about this send: the button reads Send anyway, and onSend goes ahead despite them. */
  anyway?: boolean;
  onSend(): void;
  /** The menu's Send now: now, whatever onSend's warned send was for (onSend if absent). */
  onSendNow?(): void;
  /** Sends at at, unix milliseconds. */
  onSendLater(at: number): void;
  /** Shows entries as the system's menu: the id chosen, "" for none. */
  menu: PopupMenu;
  t: T;
}) {
  const off = sending || frozen;
  const later = useSendMenu({ off, onSendNow, onSendLater, menu, t });
  const options = (e: React.MouseEvent<HTMLElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    void later.openAt(Math.round(box.left), Math.round(box.bottom));
  };
  return (
    <ButtonGroup ref={anchor} className="ml-auto">
      <Button disabled={off} onClick={onSend}>
        {t(anyway ? "compose.send_anyway" : "compose.send")}
      </Button>
      <Button
        className="w-6"
        size="icon"
        disabled={off}
        aria-label={t("compose.send_options")}
        title={t("compose.send_options")}
        onClick={options}
      >
        <RiArrowDownSLine />
      </Button>
      {later.dialog}
    </ButtonGroup>
  );
}
