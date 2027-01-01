import { FakeAgentAccessService } from '../../../services/agentaccess/__tests__/FakeAgentAccessService'
import { agentAccessServiceKey } from '../../../services/agentaccess/agentAccessService'
import { FakeAgentsMdService } from '../../../services/agentsmd/__tests__/FakeAgentsMdService'
import { agentsMdServiceKey } from '../../../services/agentsmd/agentsMdService'
import { FakeCommandHistoryService } from '../../../services/commandhistory/__tests__/FakeCommandHistoryService'
import { commandHistoryServiceKey } from '../../../services/commandhistory/commandHistoryService'
import { FakeCredentialService } from '../../../services/credentials/__tests__/FakeCredentialService'
import { credentialServiceKey } from '../../../services/credentials/credentialService'
import { FakeForwardService } from '../../../services/forward/__tests__/FakeForwardService'
import { forwardServiceKey } from '../../../services/forward/forwardService'
import { FakeHostIconService } from '../../../services/hosticons/__tests__/FakeHostIconService'
import { hostIconServiceKey } from '../../../services/hosticons/hostIconService'
import { FakeHostKeyService } from '../../../services/hostkey/__tests__/FakeHostKeyService'
import { hostKeyServiceKey } from '../../../services/hostkey/hostKeyService'
import { FakeHostTrialService } from '../../../services/hosttrial/__tests__/FakeHostTrialService'
import { hostTrialServiceKey } from '../../../services/hosttrial/hostTrialService'
import { FakeKeyAuthService } from '../../../services/keyauth/__tests__/FakeKeyAuthService'
import { FakeSshKeyService } from '../../../services/keyauth/__tests__/FakeSshKeyService'
import { FakeUserAgentService } from '../../../services/keyauth/__tests__/FakeUserAgentService'
import { keyAuthServiceKey } from '../../../services/keyauth/keyAuthService'
import { sshKeyServiceKey } from '../../../services/keyauth/sshKeyService'
import { userAgentServiceKey } from '../../../services/keyauth/userAgentService'
import { FakePolicyService } from '../../../services/policy/__tests__/FakePolicyService'
import { policyServiceKey } from '../../../services/policy/policyService'
import { FakeShellIntegrationService } from '../../../services/shellintegration/__tests__/FakeShellIntegrationService'
import { shellIntegrationServiceKey } from '../../../services/shellintegration/shellIntegrationService'
import { FakeSudoService } from '../../../services/sudo/__tests__/FakeSudoService'
import { sudoServiceKey } from '../../../services/sudo/sudoService'

/**
 * The fakes of every service the form, the sections in `hostFormSections` and
 * `hostSettingsSections` inject, one line per feature. Every test that mounts
 * the real host form provides them, so a new section breaks no other feature's
 * test. A test that drives one of the services provides its own after these.
 *
 * @example const provide = { ...hostSectionFakes(), [hostServiceKey as symbol]: hosts }
 */
export function hostSectionFakes(): Record<symbol, object> {
  return {
    [agentAccessServiceKey as symbol]: new FakeAgentAccessService(),
    [agentsMdServiceKey as symbol]: new FakeAgentsMdService(),
    [commandHistoryServiceKey as symbol]: new FakeCommandHistoryService(),
    [credentialServiceKey as symbol]: new FakeCredentialService(),
    [forwardServiceKey as symbol]: new FakeForwardService(),
    [hostIconServiceKey as symbol]: new FakeHostIconService(),
    [hostKeyServiceKey as symbol]: new FakeHostKeyService(),
    [hostTrialServiceKey as symbol]: new FakeHostTrialService(),
    [keyAuthServiceKey as symbol]: new FakeKeyAuthService(),
    [policyServiceKey as symbol]: new FakePolicyService(),
    [shellIntegrationServiceKey as symbol]: new FakeShellIntegrationService(),
    [sshKeyServiceKey as symbol]: new FakeSshKeyService(),
    [sudoServiceKey as symbol]: new FakeSudoService(),
    [userAgentServiceKey as symbol]: new FakeUserAgentService(),
  }
}
