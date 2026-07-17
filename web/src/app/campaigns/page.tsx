"use client";

import { useTriggerCampaign } from "@/hooks/mutations/useTriggerCampaign";
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Button } from "@/components/ui/button";
import { Send, Rocket } from "lucide-react";

export default function CampaignsPage() {
  const triggerCampaignMutation = useTriggerCampaign();

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-3xl font-bold tracking-tight">Campaigns</h1>
        <p className="text-muted-foreground mt-2">Trigger and manage email campaigns.</p>
      </div>

      <div className="grid gap-6">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Rocket className="w-5 h-5 text-primary" />
              Launch New Campaign
            </CardTitle>
            <CardDescription>
              This will send the current email template to all active contacts in your database using the Go worker pool.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button 
              size="lg" 
              onClick={() => triggerCampaignMutation.mutate()} 
              disabled={triggerCampaignMutation.isPending}
              className="gap-2"
            >
              <Send className="w-4 h-4" />
              {triggerCampaignMutation.isPending ? "Launching..." : "Trigger Campaign"}
            </Button>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
