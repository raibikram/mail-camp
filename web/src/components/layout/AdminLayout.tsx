"use client";

import * as React from "react";
import { Mail, LayoutDashboard, Users, Send, LogOut } from "lucide-react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/hooks/useAuth";
import { getStoredToken } from "@/lib/authToken";
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarProvider,
} from "@/components/ui/sidebar";

const CHROMELESS_ROUTES = ["/login"];

const navItems = [
  { title: "Dashboard", icon: LayoutDashboard, href: "/" },
  { title: "Contacts", icon: Users, href: "/contacts" },
  { title: "Campaigns", icon: Send, href: "/campaigns" },
];

function AppSidebar() {
  const pathname = usePathname();
  const { logout } = useAuth();

  return (
    <Sidebar variant="inset">
      <SidebarHeader className="h-16 flex items-center justify-center border-b border-border/50">
        <div className="flex items-center gap-2 px-4 w-full">
          <div className="bg-primary/20 p-2 rounded-lg">
            <Mail className="w-5 h-5 text-primary" />
          </div>
          <span className="font-bold text-lg tracking-tight">Email Camp</span>
        </div>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Menu</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {navItems.map((item) => (
                <SidebarMenuItem key={item.title}>
                  <SidebarMenuButton
                    isActive={pathname === item.href}
                    tooltip={item.title}
                    render={
                      <Link href={item.href}>
                        <item.icon />
                        <span>{item.title}</span>
                      </Link>
                    }
                  />
                </SidebarMenuItem>
              ))}
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              tooltip="Sign out"
              onClick={logout}
            >
              <LogOut />
              <span>Sign out</span>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
    </Sidebar>
  );
}

function AuthGate({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const [token] = React.useState(() =>
    typeof window === "undefined" ? null : getStoredToken()
  );

  React.useEffect(() => {
    if (!token) {
      router.replace("/login");
    }
  }, [token, router]);

  if (!token) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-background text-muted-foreground text-sm">
        Checking session…
      </div>
    );
  }

  return <>{children}</>;
}

export function AdminLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();

  if (CHROMELESS_ROUTES.includes(pathname)) {
    return <>{children}</>;
  }

  return (
    <AuthGate>
      <SidebarProvider>
        <div className="flex min-h-screen w-full bg-background dark text-foreground">
          <AppSidebar />
          <main className="flex-1 overflow-y-auto">
            <div className="p-8 max-w-6xl mx-auto space-y-8">{children}</div>
          </main>
        </div>
      </SidebarProvider>
    </AuthGate>
  );
}
