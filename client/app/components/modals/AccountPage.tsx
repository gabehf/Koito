import { useAppContext } from "~/providers/AppProvider";
import LoginForm from "./LoginForm";
import Account from "./Account";

interface Props {
  oidcError?: string;
  oidcLinked?: boolean;
}

export default function AuthForm({ oidcError, oidcLinked }: Props) {
  const { user } = useAppContext();

  return (
    <>
      {user ? (
        <Account oidcError={oidcError} oidcLinked={oidcLinked} />
      ) : (
        <LoginForm oidcError={oidcError} />
      )}
    </>
  );
}
