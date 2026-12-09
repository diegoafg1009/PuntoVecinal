# Spec Delta

## ADDED Requirements

### Requirement: Sign-in screens have no navigation
The app SHALL NOT show any navigation bar on the sign-in screen nor on the screen that finishes a sign-in.

#### Scenario: Sign-in screen
- **WHEN** the neighbor is on «Iniciar sesión»
- **THEN** no top bar, bottom bar or header is shown

## REMOVED Requirements

### Requirement: Sections without content show «Próximamente»
**Reason**: Perfil now has content: the identity header and «Iniciar sesión» or «Cerrar sesión».
**Migration**: See the `profile` capability.
