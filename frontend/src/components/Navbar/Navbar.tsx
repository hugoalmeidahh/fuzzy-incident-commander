import { useState, useEffect, useRef } from "react";
import { Link, useLocation, useNavigate } from "react-router-dom";
import { BdsIcon, BdsAvatar, BdsTypo } from "blip-ds/dist/blip-ds-react";
import { CustomSelect } from "../CustomSelect";
import { useAppDispatch, useAppSelector } from "../../hooks/redux";
import { logout, setCurrentAccount } from "../../store/authSlice";
import { ROUTES } from "../../constants/routes";
import "./Navbar.scss";

export function Navbar() {
  const location = useLocation();
  const navigate = useNavigate();
  const dispatch = useAppDispatch();
  const { user, accounts, currentAccount } = useAppSelector(
    (state) => state.auth
  );
  const [isUserMenuOpen, setIsUserMenuOpen] = useState(false);
  const userMenuRef = useRef<HTMLDivElement>(null);

  const isActive = (path: string) => location.pathname === path;

  const handleLogout = () => {
    dispatch(logout());
    navigate(ROUTES.LOGIN);
  };

  const handleAccountChange = (accountId: string) => {
    const account = accounts.find((acc) => String(acc.id) === accountId);
    if (account) {
      dispatch(setCurrentAccount(account));
    }
  };

  const accountOptions = accounts.map((account) => ({
    value: String(account.id),
    label: account.name,
  }));

  const getInitials = (name: string): string => {
    return name
      .split(" ")
      .map((word) => word[0])
      .join("")
      .toUpperCase()
      .slice(0, 2);
  };

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (
        userMenuRef.current &&
        !userMenuRef.current.contains(event.target as Node)
      ) {
        setIsUserMenuOpen(false);
      }
    };

    if (isUserMenuOpen) {
      document.addEventListener("mousedown", handleClickOutside);
    }

    return () => {
      document.removeEventListener("mousedown", handleClickOutside);
    };
  }, [isUserMenuOpen]);

  return (
    <header className="navbar">
      <div className="navbar__container">
        <div className="navbar__logo">
          <BdsTypo bold="bold" className="navbar__logo-text">
            Incident Commander
          </BdsTypo>
        </div>

        <nav className="navbar__nav">
          <Link
            to={ROUTES.DASHBOARD}
            className={`navbar__nav-link ${
              isActive(ROUTES.DASHBOARD) ? "navbar__nav-link--active" : ""
            }`}
          >
            <BdsIcon name="company" size="small"></BdsIcon>
            <span>Dashboard</span>
          </Link>
          <Link
            to={ROUTES.INCIDENTS}
            className={`navbar__nav-link ${
              isActive(ROUTES.INCIDENTS) ? "navbar__nav-link--active" : ""
            }`}
          >
            <BdsIcon name="list" size="small"></BdsIcon>
            <span>Incidents</span>
          </Link>
        </nav>

        <div className="navbar__actions">
          {/* Notifications removido temporariamente */}

          {/* Seletor de Account */}
          {currentAccount && accounts.length > 0 && (
            <div className="navbar__account-selector">
              <CustomSelect
                value={String(currentAccount.id)}
                options={accountOptions}
                onChange={handleAccountChange}
              />
            </div>
          )}

          <div className="navbar__user-menu" ref={userMenuRef}>
            <div
              className="navbar__user-button"
              onClick={() => setIsUserMenuOpen(!isUserMenuOpen)}
              style={{ cursor: "pointer" }}
            >
              <BdsAvatar
                size="small"
                name={user?.name || "User"}
                thumbnail={user?.thumbnail}
              >
                {user?.name && !user?.thumbnail && getInitials(user.name)}
              </BdsAvatar>
              {user && (
                <BdsTypo
                  variant="fs-14"
                  bold="bold"
                  className="navbar__user-name"
                >
                  {user.name}
                </BdsTypo>
              )}
            </div>

            {isUserMenuOpen && user && (
              <div className="navbar__user-dropdown">
                <div className="navbar__user-info">
                  <BdsTypo variant="fs-14" bold="bold">
                    {user.name}
                  </BdsTypo>
                  <BdsTypo variant="fs-12" color="ghost">
                    {user.email}
                  </BdsTypo>
                  {currentAccount && (
                    <BdsTypo
                      variant="fs-12"
                      color="ghost"
                      className="navbar__account-info"
                    >
                      <BdsIcon name="company" size="small"></BdsIcon>
                      {currentAccount.name}
                    </BdsTypo>
                  )}
                </div>
                <div className="navbar__dropdown-divider"></div>
                <button className="navbar__dropdown-item">
                  <BdsIcon name="settings" size="small"></BdsIcon>
                  <BdsTypo variant="fs-14">Configurações</BdsTypo>
                </button>
                <button
                  className="navbar__dropdown-item"
                  onClick={handleLogout}
                >
                  <BdsIcon name="logout" size="small"></BdsIcon>
                  <BdsTypo variant="fs-14">Sair</BdsTypo>
                </button>
              </div>
            )}
          </div>
        </div>
      </div>
    </header>
  );
}
