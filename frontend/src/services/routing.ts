import { AppService } from "../../bindings/omniproxy/internal/transport/wails"
import type {
  DefaultRoute,
  Input,
  Item,
  Preview,
} from "../../bindings/omniproxy/internal/application/routing"
import type { Rule } from "../../bindings/omniproxy/internal/core/routing"

export type {
  DefaultRoute as DefaultModelRoute,
  Input as RouteInput,
  Item as RouteItem,
  Preview as RoutePreview,
  Rule as RoutingRule,
}

/** 路由模式：聚合把同名模型合成一行，独立让每个服务商的模型各占一行。 */
export type RoutingMode = "aggregate" | "independent"

export async function getRoutingMode(): Promise<RoutingMode> {
  return (await AppService.RoutingMode()) === "independent" ? "independent" : "aggregate"
}
export function setRoutingMode(mode: RoutingMode): Promise<string> {
  return AppService.SetRoutingMode(mode)
}
export function setModelEnabled(model: string, enabled: boolean): Promise<void> {
  return AppService.SetModelEnabled(model, enabled)
}
export async function listDefaultRoutes(): Promise<DefaultRoute[]> {
  return (await AppService.ListDefaultRoutes()) ?? []
}
export function setModelPreferredProvider(model: string, providerId: string): Promise<void> {
  return AppService.SetModelPreferredProvider(model, providerId)
}
export function setModelProviderOrder(model: string, providerIds: string[]): Promise<void> {
  return AppService.SetModelProviderOrder(model, providerIds)
}
export async function listRoutes(): Promise<Item[]> {
  return (await AppService.ListRoutes()) ?? []
}
export function createRoute(input: Input): Promise<Rule> {
  return AppService.CreateRoute(input)
}
export function updateRoute(id: string, input: Input): Promise<Rule> {
  return AppService.UpdateRoute(id, input)
}
export function setRouteEnabled(id: string, enabled: boolean): Promise<Rule> {
  return AppService.SetRouteEnabled(id, enabled)
}
export function deleteRoute(id: string): Promise<void> {
  return AppService.DeleteRoute(id)
}
export function previewRoute(model: string): Promise<Preview> {
  return AppService.PreviewRoute(model)
}
