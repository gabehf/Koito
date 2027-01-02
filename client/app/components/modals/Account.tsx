import {
  deleteOidcLink,
  getOidcLinks,
  logout,
  startOidcLink,
  updateUser,
  type OidcLink,
} from "api/api";
import { useEffect, useState } from "react";
import { AsyncButton } from "../AsyncButton";
import { useAppContext } from "~/providers/AppProvider";
import SubHeader from "../primitives/SubHeader";

interface Props {
  oidcError?: string;
  oidcLinked?: boolean;
}

const OIDC_ACCOUNT_ERRORS: Record<string, string> = {
  cancelled: "SSO linking was cancelled.",
  invalid_state: "SSO linking session expired. Please try again.",
  unauthorized: "Session expired while linking SSO identity.",
  already_linked: "That SSO identity is already linked to another account.",
  failed: "Failed to link SSO identity. Please try again.",
};

export default function Account({ oidcError, oidcLinked }: Props) {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPw, setConfirmPw] = useState("");
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState("");
  const [oidcLinks, setOidcLinks] = useState<OidcLink[]>([]);
  const [oidcLoading, setOidcLoading] = useState(false);
  const {
    user,
    setUsername: setCtxUsername,
    oidcEnabled,
    oidcProviderName,
  } = useAppContext();

  useEffect(() => {
    if (oidcLinked) {
      setSuccess(`Successfully linked ${oidcProviderName}`);
    } else if (oidcError) {
      setError(OIDC_ACCOUNT_ERRORS[oidcError] || OIDC_ACCOUNT_ERRORS.failed);
    }
  }, [oidcError, oidcLinked, oidcProviderName]);

  useEffect(() => {
    if (!oidcEnabled) return;
    getOidcLinks()
      .then((links) => setOidcLinks(links))
      .catch(() => {});
  }, [oidcEnabled]);

  const logoutHandler = () => {
    setLoading(true);
    logout()
      .then((r) => {
        if (r.ok) {
          window.location.reload();
        } else {
          r.json().then((r) => setError(r.error));
        }
      })
      .catch((err) => setError(err));
    setLoading(false);
  };
  const updateHandler = () => {
    setError("");
    setSuccess("");
    if (password != "" && confirmPw === "") {
      setError("confirm your new password before submitting");
      return;
    }
    setError("");
    setSuccess("");
    setLoading(true);
    updateUser(username, password)
      .then((r) => {
        if (r.ok) {
          setSuccess("sucessfully updated user");
          if (username != "") {
            setCtxUsername(username);
          }
          setUsername("");
          setPassword("");
          setConfirmPw("");
        } else {
          r.json().then((r) => setError(r.error));
        }
      })
      .catch((err) => setError(err));
    setLoading(false);
  };

  const linkOidcHandler = async () => {
    setError("");
    setSuccess("");
    setOidcLoading(true);
    try {
      const { auth_url } = await startOidcLink();
      window.location.assign(auth_url);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to start SSO link");
      setOidcLoading(false);
    }
  };

  const unlinkOidcHandler = async (id: number) => {
    setError("");
    setSuccess("");
    setOidcLoading(true);
    try {
      const r = await deleteOidcLink(id);
      if (r.ok) {
        setOidcLinks((prev) => prev.filter((l) => l.id !== id));
        setSuccess(`Unlinked ${oidcProviderName} identity`);
      } else {
        const body = await r.json();
        setError(body.error || "Failed to unlink identity");
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : "Failed to unlink identity");
    } finally {
      setOidcLoading(false);
    }
  };

  return (
    <>
      <SubHeader>Account</SubHeader>
      <div className="flex flex-col gap-6">
        <div className="flex flex-col gap-4 items-center">
          <p>
            You're logged in as <strong>{user?.username}</strong>
          </p>
          <AsyncButton loading={loading} onClick={logoutHandler}>
            Logout
          </AsyncButton>
        </div>
        {oidcEnabled && (
          <>
            <SubHeader>Single Sign-On ({oidcProviderName})</SubHeader>
            <div className="flex flex-col gap-3">
              {oidcLinks.length === 0 ? (
                <p className="text-sm opacity-80">
                  No {oidcProviderName} identity linked yet.
                </p>
              ) : (
                <div className="flex flex-col gap-2">
                  {oidcLinks.map((link) => (
                    <div
                      key={link.id}
                      className="flex items-center justify-between gap-4 rounded bg p-2 border border-(--color-border)"
                    >
                      <div className="flex flex-col min-w-0">
                        <span className="text-sm font-medium truncate">
                          {link.subject}
                        </span>
                        <span className="text-xs opacity-70 truncate">
                          {link.issuer}
                        </span>
                      </div>
                      <AsyncButton
                        loading={oidcLoading}
                        onClick={() => unlinkOidcHandler(link.id)}
                      >
                        Unlink
                      </AsyncButton>
                    </div>
                  ))}
                </div>
              )}
              <div className="w-fit">
                <AsyncButton loading={oidcLoading} onClick={linkOidcHandler}>
                  Link {oidcProviderName}
                </AsyncButton>
              </div>
            </div>
          </>
        )}
        <SubHeader>Update User</SubHeader>
        <form
          action="#"
          onSubmit={(e) => e.preventDefault()}
          className="flex flex-col gap-4"
        >
          <div className="flex gap-4">
            <input
              name="koito-update-username"
              type="text"
              placeholder="Update username"
              className="w-full mx-auto fg bg rounded p-2"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
            />
          </div>
          <div className="w-fit">
            <AsyncButton loading={loading} onClick={updateHandler}>
              Submit
            </AsyncButton>
          </div>
        </form>
        <form
          action="#"
          onSubmit={(e) => e.preventDefault()}
          className="flex flex-col gap-4"
        >
          <div className="flex gap-4">
            <input
              name="koito-update-password"
              type="password"
              placeholder="Update password"
              className="w-full mx-auto fg bg rounded p-2"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
            />
            <input
              name="koito-confirm-password"
              type="password"
              placeholder="Confirm new password"
              className="w-full mx-auto fg bg rounded p-2"
              value={confirmPw}
              onChange={(e) => setConfirmPw(e.target.value)}
            />
          </div>
          <div className="w-fit">
            <AsyncButton loading={loading} onClick={updateHandler}>
              Submit
            </AsyncButton>
          </div>
        </form>
        {success != "" && <p className="success">{success}</p>}
        {error != "" && <p className="error">{error}</p>}
      </div>
    </>
  );
}
