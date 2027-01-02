import { login } from "api/api";
import { useEffect, useState } from "react";
import { AsyncButton } from "../AsyncButton";
import SubHeader from "../primitives/SubHeader";
import { useAppContext } from "~/providers/AppProvider";

interface Props {
  oidcError?: string;
}

const OIDC_ERROR_MESSAGES: Record<string, string> = {
  unlinked:
    "This SSO identity is not linked to a Koito account. Sign in with your local password and link it in Account settings.",
  cancelled: "Single sign-on was cancelled.",
  invalid_state: "Single sign-on session expired or was invalid. Please try again.",
  unauthorized: "You must be logged in to link an SSO identity.",
  already_linked: "This SSO identity is already linked to another account.",
  failed: "Single sign-on failed. Please try again or use your local password.",
};

export default function LoginForm({ oidcError }: Props) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [remember, setRemember] = useState(false);
  const { oidcEnabled, oidcProviderName } = useAppContext();

  useEffect(() => {
    if (oidcError) {
      setError(OIDC_ERROR_MESSAGES[oidcError] || OIDC_ERROR_MESSAGES.failed);
    }
  }, [oidcError]);

  const loginHandler = () => {
    if (username && password) {
      setLoading(true);
      login(username, password, remember)
        .then((r) => {
          if (r.status >= 200 && r.status < 300) {
            window.location.reload();
          } else {
            r.json().then((r) => setError(r.error));
          }
        })
        .catch((err) => setError(err));
      setLoading(false);
    } else if (username || password) {
      setError("username and password are required");
    }
  };

  const oidcLoginHandler = () => {
    const query = remember ? "?remember_me=true" : "";
    window.location.assign(`/apis/web/v1/oidc/login${query}`);
  };

  return (
    <>
      <SubHeader>Log In</SubHeader>
      <div className="flex flex-col items-center gap-4 w-full">
        <p>
          Logging in gives you access to <strong>admin tools</strong>, such as
          updating images, merging items, deleting items, and more.
        </p>
        {oidcEnabled && (
          <div className="flex flex-col items-center gap-3 w-3/4">
            <AsyncButton loading={false} onClick={oidcLoginHandler}>
              Sign in with {oidcProviderName}
            </AsyncButton>
            <span className="text-xs opacity-70">
              or sign in with local credentials
            </span>
          </div>
        )}
        <form
          action="#"
          className="flex flex-col items-center gap-4 w-3/4"
          onSubmit={(e) => e.preventDefault()}
        >
          <input
            name="koito-username"
            type="text"
            placeholder="Username"
            className="w-full mx-auto fg bg rounded p-2"
            onChange={(e) => setUsername(e.target.value)}
          />
          <input
            name="koito-password"
            type="password"
            placeholder="Password"
            className="w-full mx-auto fg bg rounded p-2"
            onChange={(e) => setPassword(e.target.value)}
          />
          <div className="flex gap-2 items-center">
            <input
              type="checkbox"
              name="koito-remember"
              id="koito-remember"
              onChange={() => setRemember(!remember)}
            />
            <label htmlFor="koito-remember">Remember me</label>
          </div>
          <AsyncButton loading={loading} onClick={loginHandler}>
            Login
          </AsyncButton>
        </form>
        <p className="error">{error}</p>
      </div>
    </>
  );
}
