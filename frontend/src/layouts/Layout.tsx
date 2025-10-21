import { Outlet } from "react-router-dom";
import { BdsTypo } from "blip-ds/dist/blip-ds-react";
import { Navbar } from "../components/Navbar";
import "./Layout.scss";

export function Layout() {
  return (
    <div className="layout">
      <Navbar />

      <main className="layout__main">
        <Outlet />
      </main>

      <footer className="layout__footer">
        <BdsTypo variant="fs-14" color="ghost">
          © 2025 Incident Commander. Todos os direitos reservados.
        </BdsTypo>
      </footer>
    </div>
  );
}
