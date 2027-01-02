import { Settings2 } from "lucide-react";
import SettingsModal from "../modals/SettingsModal";
import SidebarItem from "./SidebarItem";
import { useEffect, useState } from "react";
import { useAppContext } from "~/providers/AppProvider";

interface Props {
  size: number;
}

export default function SidebarSettings({ size }: Props) {
  const [open, setOpen] = useState(false);
  const [initialTab, setInitialTab] = useState("Appearance");
  const [oidcError, setOidcError] = useState<string | undefined>(undefined);
  const [oidcLinked, setOidcLinked] = useState(false);
  const { updateAvailable } = useAppContext();

  useEffect(() => {
    const params = new URLSearchParams(window.location.search);
    const err = params.get("oidc_error");
    const linked = params.get("oidc_linked") === "1";
    if (err || linked) {
      if (err) setOidcError(err);
      if (linked) setOidcLinked(true);
      setInitialTab("Account");
      setOpen(true);
      params.delete("oidc_error");
      params.delete("oidc_linked");
      const nextSearch = params.toString();
      const nextUrl =
        window.location.pathname +
        (nextSearch ? `?${nextSearch}` : "") +
        window.location.hash;
      window.history.replaceState({}, "", nextUrl);
    }
  }, []);

  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      const active = document.activeElement;
      const isTyping =
        active &&
        (active.tagName === "INPUT" ||
          active.tagName === "TEXTAREA" ||
          (active as HTMLElement).isContentEditable);

      if (!isTyping && e.key === "\\") {
        e.preventDefault();
        setOpen(!open);
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => document.removeEventListener("keydown", handleKeyDown);
  }, [open]);

  return (
    <SidebarItem
      space={30}
      keyHint="\"
      name="Settings"
      onClick={() => setOpen(true)}
      modal={
        <SettingsModal
          open={open}
          setOpen={setOpen}
          initialTab={initialTab}
          oidcError={oidcError}
          oidcLinked={oidcLinked}
        />
      }
    >
      <Settings2 size={size} />
      {updateAvailable && (
        <div className="h-1.5 w-1.5 rounded-full bg-(--color-info) absolute top-1 right-1" />
      )}
    </SidebarItem>
  );
}
