import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import { getGatewayInfo } from "../../services/gateway"
import { listModelCatalog } from "../../services/models"
import { listAccounts, listProviders } from "../../services/omniproxy"
import {
  createRoute,
  deleteRoute,
  getRoutingMode,
  listRoutes,
  listDefaultRoutes,
  setModelEnabled,
  setModelPreferredProvider,
  setModelProviderOrder,
  setRoutingMode,
  previewRoute,
  setRouteEnabled,
  updateRoute,
  type RouteInput,
  type RoutingMode,
} from "../../services/routing"

export function useRouting() {
  const client = useQueryClient()
  const routes = useQuery({ queryKey: ["routes"], queryFn: listRoutes })
  const providers = useQuery({ queryKey: ["providers"], queryFn: listProviders })
  const accounts = useQuery({ queryKey: ["accounts"], queryFn: listAccounts })
  const gateway = useQuery({ queryKey: ["gateway-runtime"], queryFn: getGatewayInfo })
  const catalog = useQuery({ queryKey: ["model-catalog"], queryFn: listModelCatalog })
  const mode = useQuery({ queryKey: ["routing-mode"], queryFn: getRoutingMode })
  const defaults = useQuery({
    queryKey: [
      "default-routes",
      providers.dataUpdatedAt,
      accounts.dataUpdatedAt,
      catalog.dataUpdatedAt,
      mode.dataUpdatedAt,
    ],
    queryFn: listDefaultRoutes,
    enabled: providers.isSuccess && accounts.isSuccess && catalog.isSuccess && mode.isSuccess,
    placeholderData: keepPreviousData,
  })
  async function invalidate() {
    await Promise.all([
      client.invalidateQueries({ queryKey: ["routes"] }),
      client.invalidateQueries({ queryKey: ["default-routes"] }),
      client.invalidateQueries({ queryKey: ["routing-mode"] }),
      client.invalidateQueries({ queryKey: ["model-catalog"] }),
      client.invalidateQueries({ queryKey: ["gateway-runtime"] }),
      client.invalidateQueries({ queryKey: ["agent-clients"] }),
    ])
  }
  const create = useMutation({
    mutationFn: (input: RouteInput) => createRoute(input),
    onSuccess: invalidate,
  })
  const update = useMutation({
    mutationFn: ({ id, input }: { id: string; input: RouteInput }) => updateRoute(id, input),
    onSuccess: invalidate,
  })
  const toggle = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) => setRouteEnabled(id, enabled),
    onSuccess: invalidate,
  })
  const remove = useMutation({ mutationFn: (id: string) => deleteRoute(id), onSuccess: invalidate })
  const preview = useMutation({ mutationFn: (model: string) => previewRoute(model) })
  const preference = useMutation({
    mutationFn: ({ model, providerId }: { model: string; providerId: string }) =>
      setModelPreferredProvider(model, providerId),
    onMutate: () => preview.reset(),
    onSuccess: invalidate,
  })
  const priority = useMutation({
    mutationFn: ({ model, providerIds }: { model: string; providerIds: string[] }) =>
      setModelProviderOrder(model, providerIds),
    onMutate: () => preview.reset(),
    onSuccess: invalidate,
  })
  const routingMode = useMutation({
    mutationFn: (next: RoutingMode) => setRoutingMode(next),
    onMutate: () => preview.reset(),
    onSuccess: invalidate,
  })
  const exposure = useMutation({
    mutationFn: ({ model, enabled }: { model: string; enabled: boolean }) =>
      setModelEnabled(model, enabled),
    onMutate: () => preview.reset(),
    onSuccess: invalidate,
  })
  async function refresh() {
    preview.reset()
    await Promise.all([
      routes.refetch(),
      providers.refetch(),
      accounts.refetch(),
      gateway.refetch(),
      catalog.refetch(),
      mode.refetch(),
      defaults.refetch(),
    ])
  }
  return {
    routes,
    providers,
    accounts,
    gateway,
    catalog,
    mode,
    defaults,
    preference,
    priority,
    routingMode,
    exposure,
    create,
    update,
    toggle,
    remove,
    preview,
    refresh,
    isFetching:
      routes.isFetching ||
      providers.isFetching ||
      accounts.isFetching ||
      gateway.isFetching ||
      catalog.isFetching ||
      mode.isFetching ||
      defaults.isFetching,
  }
}
export type RoutingData = ReturnType<typeof useRouting>
