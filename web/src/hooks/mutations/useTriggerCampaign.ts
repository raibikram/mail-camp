import { useMutation } from "@tanstack/react-query";
import { campaignService } from "@/lib/api";
import { toast } from "sonner";
import { isAxiosError } from "axios";

export function useTriggerCampaign() {
  return useMutation({
    mutationFn: campaignService.triggerCampaign,
    onSuccess: () => {
      toast.success("Campaign triggered successfully! Check Mailpit.");
    },
    onError: (error: unknown) => {
      const msg = isAxiosError(error) ? error.response?.data : "Failed to trigger campaign";
      toast.error(typeof msg === "string" ? msg : "Failed to trigger campaign");
    },
  });
}
