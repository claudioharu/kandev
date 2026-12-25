import { useEffect } from "react";
import { useAppStore, useAppStoreApi } from "@/components/state-provider";
import { loadInitialExecutors } from "./initial-executor-catalogue-read";

/** Reads the shared executor catalogue. `loaded` stays false until an empty list is conclusive. */
export function useExecutorCatalogue() {
  const store = useAppStoreApi();
  const executors = useAppStore((state) => state.executors.items);
  const executorsLoaded = useAppStore((state) => state.settingsData.executorsLoaded);

  useEffect(() => {
    void loadInitialExecutors(store);
  }, [store, executors.length, executorsLoaded]);

  return { executors, loaded: executorsLoaded || executors.length > 0 };
}
