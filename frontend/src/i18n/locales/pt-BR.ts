const locale = {
  translation: {
    header: {
      language: "Idioma",
      languageModalTitle: "Escolher idioma",
      languageModalDesc: "Selecione o idioma da interface que deseja usar.",
      agreement: "Termos de Uso",
      privacy: "Política de Privacidade",
      help: "Central de Ajuda",
      logout: "Sair",
      accountCenter: "Central da Conta",
    },
    captcha: {
      securityVerification: "Verificação de segurança",
      refresh: "Atualizar",
      imageCaptcha: "Captcha de imagem",
      imageCaptchaRequired: "Por favor, complete o captcha de imagem",
    },
    legal: {
      back: "Voltar para Início",
      updatedAt: "Última atualização: {{date}}",
      agreement: {
        title: "Termos de Uso",
        updatedAt: "2026-06-16",
        intro:
          "Bem-vindo ao {{siteName}}. Antes de se registrar, fazer login, integrar ou usar os serviços de identidade unificada, leia este acordo cuidadosamente. Continuar a usar o serviço significa que você concorda em estar vinculado a este acordo.",
        sections: {
          accountTitle: "1. Conta e Login",
          accountP1:
            "Você deve fornecer informações de registro verdadeiras, legais e verificáveis e manter sua conta, senha, códigos de verificação e outras credenciais devidamente protegidas. Você é responsável por perdas causadas por má gestão de credenciais do seu lado.",
          accountP2:
            "Se atividade de login anormal, violação de política, status congelado ou riscos de segurança forem detectados, a plataforma pode exigir verificação adicional, restringir login ou suspender o acesso por motivos de segurança.",
          acceptableUseTitle: "2. Uso Aceitável",
          acceptableUseP1:
            "Você não pode usar este sistema para qualquer atividade ilegal, violação de direitos, abuso de interfaces de autenticação, solicitações em massa, preenchimento de credenciais ou qualquer comportamento que ameace a estabilidade da plataforma ou contorne controles de segurança.",
          acceptableUseP2:
            "Se você violar este acordo ou regras relacionadas, a plataforma pode suspender ou encerrar parte ou todo o seu acesso e se reserva o direito de buscar responsabilidade quando necessário.",
          authorizationTitle: "3. Autorização e Aplicativos de Terceiros",
          authorizationP1:
            "Quando você usa uma conta {{siteName}} para fazer login em um aplicativo de terceiros, o sistema solicitará seu consentimento com base nas permissões mostradas na página de autorização. Você pode recusar ou revogar esse consentimento a qualquer momento no centro de contas.",
          authorizationP2:
            "Qualquer uso de seus dados por um aplicativo de terceiros após a autorização é regido pelos próprios termos de serviço e política de privacidade desse aplicativo. A plataforma assumirá responsabilidade apenas na medida exigida por lei.",
          developerTitle: "4. Integração para Desenvolvedores",
          developerP1:
            "Os desenvolvedores devem garantir que as informações do aplicativo, URIs de redirecionamento, escopos solicitados e propósitos comerciais sejam verdadeiros, completos e continuamente válidos, e não devem induzir os usuários em erro.",
          developerP2:
            "A plataforma pode revisar, rejeitar, remover da lista, excluir ou restringir aplicativos conectados para manter a segurança e integridade do ecossistema de identidade unificada.",
          liabilityTitle: "5. Alterações nos Serviços e Limitação de Responsabilidade",
          liabilityP1:
            "Por motivos de segurança, conformidade, operações ou manutenção, a plataforma pode ajustar, atualizar, suspender ou encerrar certas interfaces, fluxos ou funções, e tentará fornecer avisos quando apropriado.",
          liabilityP2:
            "Na medida permitida por lei, a plataforma não é responsável além das obrigações legais por interrupções, dados anormais ou perdas causadas por força maior, falhas de rede, razões de terceiros ou uso inadequado do seu lado.",
accountP3:
            "Para proteger as contas de usuários e desenvolvedores, a plataforma pode realizar avaliações de risco em cenários como login por senha, login por código, login por passkey, login por QR code, vinculação de número de telefone, alteração de e-mail, alteração de número de telefone, alteração de senha, configuração de MFA, exclusão de conta, exportação de dados e gerenciamento de aplicativos de desenvolvedor. Dependendo do resultado, a plataforma pode exigir verificação adicional, atrasar o processamento, restringir uma operação ou bloquear o acesso.",
        },
      },
      privacy: {
        title: "Política de Privacidade",
        updatedAt: "2026-06-16",
        intro:
          "O {{siteName}} valoriza suas informações pessoais e segurança da conta. Esta política explica como coletamos, usamos, armazenamos, compartilhamos e protegemos suas informações, bem como os direitos disponíveis para você.",
        sections: {
          dataCollectionTitle: "1. Informações que Coletamos",
          dataCollectionP1:
            "Quando você se registra, faz login ou usa serviços de conta, podemos coletar seu país de registro, endereço de e-mail, número de telefone, hash de senha, sessões de login, IP do dispositivo, registros de autorização e logs de segurança necessários.",
          dataCollectionP2:
            "Quando você faz upload de um avatar, altera seu perfil, vincula um número de telefone, habilita MFA ou autoriza um aplicativo de terceiros, processamos as informações que você envia conforme necessário para fornecer essa função.",
dataCollectionP3:
            "Para identificar apropriação de contas, credential stuffing, dispositivos anormais, redes anormais, solicitações automatizadas e operações de alto risco, também podemos coletar ou gerar impressões digitais de dispositivos, identificadores de chave pública do dispositivo, tipo de cliente, sinais de risco do dispositivo, motivos de falha de login, resultados de verificação de código, região de IP ou rótulos de risco regional, histórico de login, pontuações de risco, níveis de risco e ações tomadas. Não coletamos contatos, conteúdo de SMS, registros de chamadas, álbuns de fotos, localização precisa, conteúdo do microfone ou da câmera para fins de controle de risco da conta.",
          dataUsageTitle: "2. Como Usamos as Informações",
          dataUsageP1:
            "Usamos informações relevantes para fornecer registro de conta, autenticação de login, entrega de códigos de verificação, controle de risco, confirmação de autorização, revisão de aplicativos de desenvolvedores, notificações de segurança da conta e manutenção de confiabilidade do serviço.",
          dataUsageP2:
            "Também analisamos logs e estatísticas com base na necessidade mínima para detectar atividades anormais, melhorar a experiência do produto e fortalecer a segurança.",
dataUsageP3:
            "As informações de controle de risco são usadas principalmente para decidir se o login ou a continuação de operações sensíveis será permitido, se será exigida verificação adicional por e-mail ou SMS, se será exigida a vinculação de um número de telefone, se o bloqueio por tentativas falhas será acionado, se um evento de risco será registrado, ou para ajudar os administradores a investigar problemas de segurança. As informações de risco relatadas pelo cliente são usadas apenas como sinal auxiliar e não são usadas isoladamente para reduzir decisões de segurança.",
          dataSharingTitle: "3. Compartilhamento e Divulgação",
          dataSharingP1:
            "Só fornecemos informações de identidade ou dados relacionados ao escopo mostrado na página de autorização para aplicativos de terceiros quando você autoriza explicitamente.",
          dataSharingP2:
            "Exceto quando exigido por lei, solicitações regulatórias, proteção do interesse público ou necessidades de segurança do sistema, não vendemos ou compartilhamos ilegalmente suas informações pessoais com terceiros não relacionados.",
          userRightsTitle: "4. Seus Direitos",
          userRightsP1:
            "Você pode revisar e atualizar seu perfil, vínculos, registros de autorização e configurações de segurança no centro de contas, e pode revogar consentimentos de aplicativos ou enviar uma solicitação de exclusão de conta.",
          userRightsP2:
            "Se você acredita que suas informações estão incorretas, processadas indevidamente ou usadas além da necessidade, pode entrar em contato com o operador da plataforma ou exercer seus direitos sob a lei aplicável.",
          securityTitle: "5. Proteção e Retenção",
          securityP1:
            "Usamos controles de acesso, hash de senha, expiração de códigos de verificação, logs de auditoria e minimização de dados para proteger suas informações pessoais e dados de autenticação.",
          securityP2:
            "Sujeito a requisitos legais e comerciais, retemos suas informações apenas pelo tempo necessário para cumprir os propósitos do serviço; após a exclusão da conta ou expiração dos períodos de retenção, excluiremos ou anonimizaremos os dados de acordo com a política.",
securityP3:
            "Os registros de risco, o histórico de login, os perfis de dispositivo e os registros de tentativas falhas são mantidos pelo período necessário para auditoria de segurança, tratamento de disputas, investigação de ataques e conformidade. Reduzimos os riscos de vazamento e uso indevido por meio de hashing, controles de acesso, privilégios mínimos e registros de auditoria.",
        },
      },
    },
    auth: {
      noAccount: "Não tem uma conta?",
      registerNow: "Registre-se agora",
      registerPageTitle: "Criar Conta",
      registerPageSubtitle:
        "Complete o registro com seu país, e-mail e código de verificação de e-mail.",
      registerDisabled: "O registro está atualmente desativado",
      registerSuccess:
        "Registro bem-sucedido. Faça login usando sua senha.",
      phoneBindingRequiredAfterRegister:
        "Registro bem-sucedido. Vincule seu número de telefone primeiro para ativar a conta.",
      registerFailed: "Falha no registro",
      country: "País",
      countryRequired: "Selecione um país",
      registerCode: "Código de e-mail",
      registerCodeRequired: "Digite o código de verificação de e-mail",
      registerCodePlaceholder: "Digite o código de 6 dígitos",
      sendRegisterCode: "Enviar código",
      sendRegisterCodeSuccess:
        "O código de verificação foi enviado. Verifique sua caixa de entrada.",
      sendRegisterCodeFailed: "Falha ao enviar código de verificação",
      legalConsentPrefix: "Li e aceito",
      legalConsentAnd: "e",
      accountAgreement: "Termos de uso da conta",
      accountPrivacyPolicy: "Política de privacidade da conta",
      legalConsentRequired: "Por favor, leia e aceite os Termos de uso da conta e a Política de privacidade da conta",
      backToLoginWithAccount: "Já tem uma conta? Faça login",
      forgotPassword: "Esqueceu a senha?",
      forgotPasswordPageTitle: "Redefinir Senha",
      forgotPasswordPageSubtitle:
        "Redefina sua senha de login usando seu e-mail registrado e código de verificação.",
      forgotPasswordPrompt: "Esqueceu sua senha?",
      forgotPasswordAction: "Recuperar",
      forgotPasswordDesc:
        "Após verificar seu e-mail com um código, você pode definir uma nova senha de login diretamente.",
      forgotPasswordHint:
        "Digite seu e-mail registrado, o código de verificação e uma nova senha. Você pode fazer login com a nova senha imediatamente após o envio.",
      goToOtpLogin: "Usar login com código de e-mail",
      resetCode: "Código de recuperação",
      sendResetCode: "Enviar código de recuperação",
      sendResetCodeSuccess:
        "O código de recuperação foi enviado. Verifique sua caixa de entrada.",
      sendResetCodeFailed: "Falha ao enviar código de recuperação",
      resetPassword: "Redefinir senha",
      resetPasswordSuccess:
        "Senha redefinida com sucesso. Faça login usando sua nova senha.",
      resetPasswordFailed: "Falha ao redefinir a senha",
      newPassword: "Nova senha",
      confirmNewPassword: "Confirmar nova senha",
      newPasswordPlaceholder: "Digite uma senha com pelo menos 8 caracteres",
      confirmPassword: "Confirmar senha",
      confirmPasswordPlaceholder: "Digite a senha novamente",
      backToLogin: "Voltar para o login",
      emailRequired: "Digite seu e-mail",
      passwordRequired: "Digite sua senha",
      otpCodeRequired: "Digite o código de verificação de e-mail",
      phoneRequired: "Digite seu número de telefone",
      phoneOtpCodeRequired: "Digite o código de verificação SMS",
      emailInvalid: "Digite um endereço de e-mail válido",
      resetCodeRequired: "Digite o código de recuperação",
      resetCodePlaceholder: "Digite o código de recuperação de 6 dígitos",
      newPasswordRequired: "Digite uma nova senha",
      confirmNewPasswordRequired: "Confirme a nova senha novamente",
      newPasswordMinLength: "A nova senha deve ter pelo menos 8 caracteres",
      passwordMinLength: "A senha deve ter pelo menos 8 caracteres",
      newPasswordMismatch: "As duas novas senhas não correspondem",
      passwordMismatch: "As duas senhas não correspondem",
      registrationClosed: "O registro está atualmente fechado",
      login: "Entrar",
      passkeyLogin: "Passkey",
      passkeyLoginDesc:
        "Use uma passkey já vinculada a este site no seu dispositivo ou conta do sistema.",
      passkeyLoginButton: "Usar passkey",
      passkeyLoginHint:
        "Você deve vincular uma passkey no centro de contas antes de usá-la aqui.",
      passkeyLoginSuccess: "Passkey adicionada com sucesso",
      passkeyNotAvailable:
        "Nenhuma passkey disponível para este site neste dispositivo. Use outro método de login.",
      qrLogin: "Login com QR code",
      qrLoginDesc: "Faça login escaneando o QR code com o aplicativo MySSO.",
      qrLoginScanned: "QR code escaneado. Confirme o login no aplicativo.",
      qrLoginScannedMask: "Este QR code foi escaneado",
      qrLoginCancelled: "Login QR cancelado",
      qrLoginExpired: "QR code expirado. Atualize.",
      qrLoginRefresh: "Atualizar QR code",
      downloadApp: "Baixar aplicativo",
      passwordLogin: "Senha",
      otpLogin: "Código de e-mail",
      phoneOtpLogin: "Código de telefone",
      email: "E-mail",
      phone: "Número de telefone",
      password: "Senha",
      otpCode: "Código de e-mail",
      phoneOtpCode: "Código SMS",
      mfaCode: "Código 2FA",
      mfaPlaceholder: "Deixe em branco se a autenticação de dois fatores não estiver habilitada",
      sendOtpCode: "Enviar código de e-mail",
      sendOtpCodeSuccess:
        "O código de e-mail foi enviado. Verifique sua caixa de entrada.",
      sendOtpCodeFailed: "Falha ao enviar código de verificação",
      sendOtpCodeEmailRequired: "Digite seu e-mail antes de solicitar um código",
      sendPhoneOtpCode: "Enviar código SMS",
      sendPhoneOtpCodeSuccess:
        "O código SMS foi enviado. Verifique seu telefone.",
      sendPhoneOtpCodeFailed: "Falha ao enviar código SMS",
      sendPhoneBindingCode: "Enviar código de vínculo",
      sendPhoneBindingCodeSuccess:
        "O código de vínculo do telefone foi enviado. Verifique seu telefone.",
      sendPhoneBindingCodeFailed: "Falha ao enviar código de vínculo do telefone",
      securityCaptcha: "Verificação de segurança",
      securityCaptchaPlaceholder:
        "Digite o valor de verificação de segurança e tente novamente",
      securityCaptchaHelp:
        "Quando o dispositivo ou IP atual envia solicitações com muita frequência, complete esta verificação de segurança antes de solicitar outro código.",
      securityCaptchaRequiredTip:
        "O volume de solicitações está alto. Complete a verificação de segurança antes de solicitar outro código.",
      sendOtpCodePhoneRequired: "Digite seu número de telefone antes de solicitar um código",
      phoneBindingPageTitle: "Vincular número de telefone",
      phoneBindingRegisterDesc:
        "Esta conta atingiu a regra de risco pós-registro. Vincule um número de telefone antes de continuar.",
      phoneBindingLoginDesc:
        "Esta conta atingiu a regra de risco de login. Vincule um número de telefone antes de continuar.",
      completePhoneBinding: "Vincular e continuar",
      phoneBindingSuccess:
        "Número de telefone vinculado com sucesso. A conta está ativa novamente.",
      mfaVerifyTitle: "Verificação de dois fatores",
      mfaVerifyEmailHint:
        "Um código de verificação foi enviado para {{target}}. Digite-o para continuar o login.",
      mfaVerifyPhoneHint:
        "Um código de verificação foi enviado para {{target}}. Digite-o para continuar o login.",
      loginStepUpTitle: "Verificação adicional de login",
      loginStepUpEmailDesc:
        "Este login requer verificação adicional de e-mail. Um código será enviado para {{email}}.",
      loginStepUpSMSDesc:
        "Este login requer verificação adicional de telefone. Um código será enviado para {{phone}}.",
      loginStepUpDualDesc:
        "Este login requer verificação tanto de e-mail quanto de telefone. E-mail: {{email}}, telefone: {{phone}}.",
      loginStepUpExpired:
        "A sessão de verificação adicional de login expirou. Faça login novamente.",
      forcedMfaEnrollmentTitle: "A autenticação de dois fatores deve estar habilitada",
      forcedMfaEnrollmentDesc:
        "Um administrador requer que esta conta habilite a autenticação de dois fatores antes que este login possa ser concluído.",
      forcedMfaEnrollmentExpired:
        "A sessão de registro forçado de MFA expirou. Faça login novamente.",
      completeForcedMfaEnrollment: "Habilitar e continuar",
      cancelForcedMfaEnrollment: "Cancelar e voltar para o login",
      verifyAndLogin: "Verificar e entrar",
      deletionConfirmTitle: "Solicitação de exclusão da conta enviada",
      deletionConfirmScheduledAt: "Horário programado para exclusão: {{date}}",
      deletionConfirmDesc:
        "Fazer login novamente cancelará a exclusão.",
      deletionConfirmContinue: "Continuar e cancelar exclusão",
      deletionConfirmExpired: "A confirmação expirou, faça login novamente",
      deletionConfirmFailed: "Falha na confirmação, faça login novamente",
      logoutProgressTitle: "Saindo",
      logoutProgressDesc:
        "A sessão de identidade foi limpa e os aplicativos conectados estão sendo desconectados.",
      loginFailed: "Falha no login",
      oidcCallbackFailed: "Falha no retorno de chamada OIDC",
      appRejected: "Aplicativo rejeitado",
      appRejectedWithReason: "Aplicativo rejeitado: {{reason}}",
      appNotFound: "Aplicativo não encontrado",
      accessDenied: "Acesso negado",
      tokenExchangeFailed: "Falha na troca de token",
      callbackContextExpiredTitle: "Sign-in session expired or unavailable",
      callbackContextExpiredDesc: "You may have stayed on the sign-in page too long, opened a bookmarked link, or switched browser tabs. Click Sign In Again below to start a fresh secure sign-in.",
      callbackMissingParams: "Callback parameters are missing or invalid",
      callbackActionHint: "Click the button below to start a fresh sign-in. If the issue persists, refresh the page and try again.",
      retryLogin: "Sign In Again",
      backToHome: "Back to Home",
      authorize: {
        title: "Use {{siteName}} para fazer login em {{appName}}",
        desc: "Este aplicativo está solicitando as seguintes informações e permissões. Após a confirmação, você retornará ao aplicativo de negócios para concluir o login.",
        chooseAccountTitle: "Você já está logado no {{siteName}}",
        chooseAccountDesc:
          "Escolha se deseja continuar com a conta atual ou fazer login com uma conta diferente primeiro.",
        currentAccountFallback: "Conta atual",
        useCurrentAccount: "Continuar com esta conta",
        useAnotherAccount: "Fazer login com outra conta",
        permissionTitle: "Permissões solicitadas",
        permissionCount: "{{count}} itens",
        agreement:
          "Li e concordo em conceder as permissões listadas acima",
        confirm: "Confirmar e continuar",
        cancel: "Cancelar e voltar para o login",
        errors: {
          applicationDisabled: "Aplicativo desativado",
          applicationRejected: "Aplicativo rejeitado",
          applicationRejectedWithReason: "Aplicativo rejeitado: {{reason}}",
          applicationAccessRestricted: "Acesso ao aplicativo restrito",
          applicationAccessBanned: "Acesso ao aplicativo banido",
          applicationAccessBannedWithReason: "Acesso ao aplicativo banido: {{reason}}",
          applicationNotApproved: "Aplicativo não aprovado",
          applicationNotFound: "Aplicativo não encontrado",
          forbidden: "Você não tem permissão para acessar este aplicativo",
          unsupportedResponseType: "Tipo de resposta não suportado",
          redirectUriMismatch: "URI de redirecionamento não corresponde",
          scopeNotAllowed: "Escopo solicitado não permitido",
          openidScopeRequired: "O escopo openid é obrigatório",
          codeChallengeMethodRequiresCodeChallenge: "Um code challenge é necessário quando code_challenge_method é fornecido",
          unsupportedCodeChallengeMethod: "Método de code challenge não suportado",
          promptNoneMustNotBeCombinedWithOtherValues: "O valor none do parâmetro prompt não pode ser combinado com outros valores",
          invalidMaxAge: "Valor max_age inválido",
          acrValuesNotSatisfied: "A sessão de login atual não satisfaz os requisitos de contexto de autenticação solicitados",
          consentRequired: "Consentimento adicional é necessário",
          loginRequired: "Faça login novamente para continuar",
          authorizeFailed: "Falha na autorização. Tente novamente.",
          loadAuthorizationSettingsFailed: "Falha ao carregar as configurações de autorização",
          networkRequestFailed: "Falha na solicitação de rede. Verifique sua conexão e tente novamente.",
          apiReturnedHtml: "O serviço de autorização retornou uma página inesperada. Verifique a configuração da API ou do proxy reverso.",
        },
        scopes: {
          openidTitle: "Confirme sua identidade",
          openidDesc:
            "Usado para verificar se a conta logada atual pertence a você e estabelecer a sessão básica de login.",
          profileTitle: "Acesse seu perfil público",
          profileDesc:
            "Inclui seu nome de exibição, avatar e outros dados públicos do perfil para exibição no aplicativo.",
          emailTitle: "Acesse suas informações de e-mail",
          emailDesc:
            "Usado para mostrar o e-mail da sua conta ou suportar notificações e vinculação de conta quando necessário.",
          phoneTitle: "Acesse seu número de telefone",
          phoneDesc:
            "Usado para identificação da conta, notificações ou verificação de segurança quando necessário.",
          countryTitle: "Acessar suas informações de país/região",
          countryDesc: "Permite ler o país ou a região selecionados no cadastro da sua conta.",
          gatewayReadTitle: "Acesse APIs de negócios protegidas",
          gatewayReadDesc:
            "Permite que o aplicativo acesse recursos protegidos como sua identidade autorizada.",
          customTitle: "Solicitando permissão: {{scope}}",
          customDesc:
            "Este aplicativo está solicitando uma permissão de negócios adicional. Revise cuidadosamente antes de continuar.",
        },
      },
      sessionConflict: {
        title: "Contas diferentes detectadas neste navegador",
        desc: "A conta lembrada por esta janela não corresponde à conta atualmente ativa do navegador. Apenas uma conta principal pode permanecer ativa no mesmo navegador ao mesmo tempo. Escolha com qual conta deseja continuar.",
        browserAccount: "Conta ativa do navegador",
        thisWindowAccount: "Conta anterior desta janela",
        useBrowserAccount: "Usar conta ativa do navegador",
        useThisWindowAccount: "Voltar para a conta desta janela",
        relogin: "Sair e fazer login novamente",
      },
    },
    nav: {
      security: "Login e Segurança",
      profile: "Perfil",
      privacy: "Central de Privacidade",
      bindings: "Aplicativos Autorizados",
      help: "Central de Ajuda",
    },
    common: {
      loadingFailed: "Falha ao carregar",
      revokeFailed: "Falha ao revogar consentimento",
      revokeSuccess: "Consentimento revogado",
      confirm: "Confirmar",
      sendCode: "Enviar código",
      sendCodeSuccess: "Código de verificação enviado com sucesso",
      sendingCode: "Enviando",
      save: "Salvar",
      saving: "Salvando",
      edit: "Editar",
      cancel: "Cancelar",
      uploadAvatar: "Enviar avatar",
      avatarUpdated: "Avatar atualizado",
      avatarUploadFailed: "Falha ao enviar avatar",
      profileUpdated: "Perfil atualizado",
      profileUpdateFailed: "Falha ao atualizar perfil",
      imageReadFailed: "Falha ao ler imagem",
      imageProcessUnsupported:
        "Processamento de imagem não é suportado neste navegador",
      avatarConvertFailed: "Falha ao converter avatar",
      unset: "Não definido",
      unsetShort: "Não definido",
      notFilled: "Não fornecido",
      noRecord: "Sem registros",
      normal: "Ativo",
      accountCenter: "Central da Conta",
      noAuthorizedApps: "Sem aplicativos autorizados",
    },
    errors: {
      emailRequiredByServer: "Digite seu e-mail",
      passwordRequiredByServer: "Digite sua senha",
      invalidCredentials: "Conta ou credenciais inválidas",
      invalidOtpCode: "O código de verificação é inválido ou expirou",
      accountFrozen: "Esta conta foi congelada",
      accountFrozenWithReason:
        "Esta conta foi congelada. Motivo: {{reason}}",
      userNotFound: "Usuário não encontrado",
      smsNotConfigured: "Envio de SMS não configurado",
      smtpNotConfigured: "Envio de e-mail não configurado",
      userStatusInvalid:
        "O status atual da conta não permite esta ação",
      invalidCurrentPhoneVerificationCode:
        "O código de verificação do telefone atual é inválido ou expirou",
      invalidNewPhoneVerificationCode:
        "O novo código de verificação do telefone é inválido ou expirou",
      currentPhoneVerificationCodeRequired:
        "Digite o código de verificação do telefone atual",
      currentPhoneNotBound:
        "Nenhum número de telefone está atualmente vinculado a esta conta",
      phoneDoesNotMatchCurrentBoundPhone:
        "O número de telefone não corresponde ao atualmente vinculado",
      phoneAlreadyBound: "Este número de telefone já está vinculado",
      newPhoneMustBeDifferent:
        "O novo número de telefone deve ser diferente do atual",
      phoneAndVerificationCodeRequired:
        "Digite o número de telefone e o novo código de verificação do telefone",
      invalidMfaCode: "O código de verificação de dois fatores é inválido ou expirou",
      unsupportedMfaMethod: "Método de autenticação de dois fatores não suportado",
      mfaNotEnabled:
        "A autenticação de dois fatores não está habilitada para esta conta",
      emailNotBound: "Nenhum e-mail está vinculado a esta conta",
      phoneNotBound: "Nenhum número de telefone está vinculado a esta conta",
      emailVerificationCodeRequired: "Digite o código de verificação de e-mail",
      invalidEmailVerificationCode:
        "O código de verificação de e-mail é inválido ou expirou",
      phoneVerificationCodeRequired: "Digite o código de verificação do telefone",
      invalidPhoneVerificationCode:
        "O código de verificação do telefone é inválido ou expirou",
      newPasswordMustBeDifferentFromCurrentPassword:
        "A nova senha deve ser diferente da senha atual",
      phoneBindingChallengeExpired:
        "A sessão de vínculo do telefone expirou. Faça login novamente ou registre-se novamente.",
      manualMfaCodeNotSendable:
        "Esta conta usa um código MFA manual e não pode enviar um código",
      emailAndPasswordRequired:
        "Digite seu e-mail e senha antes de solicitar um código de dois fatores",
      mfaChallengeExpiredOrInvalid:
        "A sessão de verificação de dois fatores expirou. Faça login novamente.",
      challengeRequired:
        "Complete o desafio de segurança antes de solicitar um código.",
      captchaRequired:
        "O volume de solicitações está alto. Complete a verificação de segurança primeiro.",
      circuitOpen:
        "O canal de entrega está temporariamente protegido. Tente novamente mais tarde.",
      cooldownActive:
        "Este alvo solicitou códigos com muita frequência. Tente novamente mais tarde.",
      passkeyChallengeExpired: "A sessão de passkey expirou. Tente novamente.",
      passkeyVerificationFailed:
        "Falha na verificação da passkey. Tente novamente ou use outro método de login.",
      passkeyAlreadyExists: "Esta passkey já está vinculada.",
      passkeyNotFound: "Passkey não encontrada.",
      passkeyBrowserUnsupported:
        "Este navegador ou dispositivo não suporta passkeys.",
      passkeyUserHandleInvalid:
        "Não foi possível identificar a conta para esta passkey.",
      invalidLoginStepUpVerificationCode:
        "O código de verificação adicional é inválido ou expirou.",
      invalidMfaEnrollmentVerificationCode: "O código de verificação para habilitar a autenticação de dois fatores é inválido ou expirou",
      loginStepUpChallengeExpiredOrInvalid:
        "A sessão de verificação adicional expirou. Faça login novamente.",
      mfaEnrollmentChallengeExpiredOrInvalid:
        "A sessão de registro forçado de MFA expirou. Faça login novamente.",
      noAvailableMfaMethodForCurrentAccount:
        "Nenhum método MFA disponível para esta conta.",
      noAvailableLoginVerificationTargetForCurrentAccount:
        "Nenhum alvo de verificação adicional disponível para esta conta.",
    },
    security: {
      loginMethods: "Métodos de login",
      phone: "Vincular número de telefone",
      phoneDesc:
        "Usado para métodos de login adicionais, verificação SMS e notificações de segurança da conta",
      bindPhone: "Vincular",
      bindPhoneTitle: "Vincular número de telefone",
      bindPhoneHint:
        "Verifique o número de telefone primeiro antes de vincular. O código de verificação será enviado para este número de telefone.",
      rebindPhoneHint:
        "Para substituir o número de telefone vinculado, verifique o número de telefone atual primeiro e depois o novo.",
      currentPhone: "Número de telefone atualmente vinculado",
      currentPhoneCode: "Código de verificação do telefone atual",
      currentPhoneCodePlaceholder:
        "Digite o código de 6 dígitos enviado para o número de telefone atual",
      sendCurrentPhoneCode: "Enviar código do telefone atual",
      newPhone: "Número de telefone",
      newPhoneCode: "Novo código de verificação do telefone",
      newPhonePlaceholder: "Digite um número de telefone, por exemplo 13800138000",
      smsCode: "Código de verificação SMS",
      smsCodePlaceholder: "Digite o código SMS de 6 dígitos",
      safeEmail: "E-mail seguro",
      safeEmailDesc: "Credencial principal usada para fazer login",
      editEmailTitle: "Alterar e-mail seguro",
      newEmail: "Novo e-mail",
      newEmailPlaceholder: "Digite o novo endereço de e-mail",
      emailCode: "Código de e-mail",
      emailCodePlaceholder: "Digite o código de 6 dígitos",
      changeEmailHint:
        "O novo e-mail deve ser verificado antes de salvar a alteração.",
      changePassword: "Alterar senha",
      changePasswordDesc:
        "Atualize regularmente sua senha de login para melhorar a segurança da conta",
      editPasswordTitle: "Alterar senha de login",
      currentPassword: "Senha atual",
      currentPasswordPlaceholder: "Digite sua senha atual",
      currentPasswordIncorrect: "A senha atual está incorreta",
      newPassword: "Nova senha",
      newPasswordPlaceholder: "Digite uma nova senha com pelo menos 8 caracteres",
      confirmPassword: "Confirmar nova senha",
      confirmPasswordPlaceholder: "Digite a nova senha novamente",
      changePasswordHint:
        "Use a nova senha na próxima vez que fizer login e evite reutilizar a antiga.",
      passwordMinLength: "A senha deve ter pelo menos 8 caracteres",
      passwordMismatch: "As duas novas senhas não correspondem",
      passwordUpdated: "Senha atualizada",
      passwordUpdateFailed: "Falha ao atualizar a senha",
      mfa: "Autenticação de dois fatores",
      mfaDesc: "Quando habilitada, verificação adicional é necessária durante o login",
      mfaTitle: "Configurar autenticação de dois fatores",
      mfaHint: "Escolha o método de segunda verificação usado durante o login.",
      mfaTitleEnable: "Habilitar autenticação de dois fatores",
      mfaTitleDisable: "Desabilitar autenticação de dois fatores",
      mfaHintEnable:
        "Escolha o método de segunda verificação usado durante o login.",
      mfaHintDisable:
        "Após desabilitar, a verificação adicional não será mais necessária durante o login.",
      mfaMethod: "Método de verificação",
      mfaMethodEmail: "Código de e-mail",
      mfaMethodSMS: "Código de telefone",
      passkeys: "Passkeys",
      passkeysDesc:
        "Após vincular, você pode fazer login diretamente do seletor de passkeys do sistema.",
      addPasskey: "Adicionar passkey",
      deletePasskey: "Excluir passkey",
      passkeyName: "Nome do dispositivo",
      passkeyNamePlaceholder: "Digite um nome reconhecível",
      passkeyLastUsed: "Último uso",
      passkeyLastUsedIP: "Último IP usado",
      passkeyCreatedAt: "Criado em",
      passkeyEmpty: "Nenhuma passkey vinculada",
      passkeyManageVerify:
        "Para proteger sua conta, verifique suas credenciais atuais antes de adicionar ou excluir uma passkey.",
      currentMfaCode: "Código MFA atual",
      currentMfaCodePlaceholder: "Digite o código do método MFA atual",
      currentMfaCodeHintEmail:
        "Complete a verificação com o código de e-mail atualmente vinculado antes de salvar.",
      currentMfaCodeHintSMS:
        "Complete a verificação com o código de telefone atualmente vinculado antes de salvar.",
      currentMfaCodeHintManual:
        "Digite o código MFA manual atualmente configurado antes de salvar.",
      accountSecurity: "Segurança da conta",
      recentLogin: "Login recente",
      recentLoginDesc: "Último horário de login bem-sucedido e IP do dispositivo",
    },
    profile: {
      title: "Perfil",
      avatar: "Avatar",
      avatarDesc:
        "A imagem será cortada no centro e convertida para webp automaticamente",
      cropAvatarTitle: "Recortar avatar",
      cropAvatarHint: "Arraste para ajustar a posição e use o controle ou a roda do mouse para dar zoom",
      cropZoom: "Zoom",
      cropReset: "Redefinir",
      cropConfirm: "Confirmar e enviar",
      cropInvalidFile: "Selecione um arquivo de imagem válido",
      nickname: "Nome de usuário",
      nicknameDesc: "Nome de exibição atual",
      gender: "Gênero",
      genderDesc: "Informação de gênero do perfil para esta conta",
      languagePreference: "Preferência de idioma",
      languagePreferenceDesc:
        "Após o login, este idioma será usado primeiro para o conteúdo da página",
      languagePreferenceSaved: "Preferência de idioma salva",
      languagePreferenceSaveFailed: "Falha ao salvar preferência de idioma",
      genderMale: "Masculino",
      genderFemale: "Feminino",
      genderOther: "Outro",
      userId: "ID do usuário",
      userIdDesc: "Identificador único da conta atual no sistema",
      nicknamePlaceholder: "Digite o nome de usuário",
      editNicknameTitle: "Editar nome de usuário",
      editGenderTitle: "Editar gênero",
      email: "Endereço de e-mail",
      emailDesc: "Usado para login, verificação e notificações de segurança",
      createdAt: "Registrado em",
      createdAtDesc: "Quando esta conta foi criada",
      country: "País de registro",
      countryDesc: "País ou região registrado no registro",
    },
    privacy: {
      title: "Central de Privacidade",
      exportTitle: "Baixar dados do usuário",
      exportDesc:
        "Exporte dados do perfil e aplicativos autorizados não revogados em formato CSV.",
      exportAction: "Baixar dados",
      exportPasswordVerifyDesc:
        "Verifique sua senha de login atual antes de baixar. O CSV incluirá dados do perfil e aplicativos autorizados não revogados.",
      exportSuccess: "Download dos dados do usuário iniciado",
      exportFailed: "Falha ao exportar dados do usuário",
      minimizeTitle: "Minimização de dados",
      minimizeDesc:
        "O sistema mantém apenas o país de registro, e-mail, consentimentos e dados essenciais de segurança de login.",
      scopeTitle: "Escopo de acesso atual",
      scopeDesc:
        "Você pode revisar os aplicativos que acessaram sua conta em Aplicativos Autorizados e revogá-los a qualquer momento.",
      statusTitle: "Status da conta",
      statusDesc:
        "Se a conta estiver congelada, o login será bloqueado até que um administrador resolva.",
      deleteTitle: "Excluir conta",
      deleteDesc:
        "Se você fizer login novamente dentro de 7 dias, a solicitação de exclusão será cancelada automaticamente. Caso contrário, a conta e os dados de consentimento serão removidos.",
      deleteWarningPrimary:
        "Excluir a conta é irreversível. Faça backup de quaisquer dados relacionados a esta conta primeiro.",
      deleteWarningSecondary:
        "Após enviar a solicitação, fazer login novamente dentro de 7 dias cancela a exclusão. Se você não fizer login dentro de 7 dias, o sistema excluirá automaticamente a conta e os dados de consentimento.",
      deleteAction: "Li e aceito as consequências",
      passwordVerifyTitle: "Verificar senha atual",
      passwordVerifyDesc:
        "Digite sua senha de login atual e complete a verificação de e-mail. Se um número de telefone estiver vinculado, a verificação de telefone também é necessária.",
      emailVerifyCode: "Código de verificação de e-mail",
      emailVerifyCodePlaceholder: "Digite o código de 6 dígitos enviado para seu e-mail",
      sendDeleteEmailCode: "Enviar código de e-mail",
      sendDeleteEmailCodeSuccess:
        "O código de verificação de e-mail foi enviado. Verifique sua caixa de entrada.",
      sendDeleteEmailCodeFailed: "Falha ao enviar código de verificação de e-mail",
      phoneVerifyCode: "Código de verificação de telefone",
      phoneVerifyCodePlaceholder: "Digite o código de 6 dígitos enviado para seu telefone",
      sendDeletePhoneCode: "Enviar código de telefone",
      sendDeletePhoneCodeSuccess:
        "O código de verificação de telefone foi enviado. Verifique seu telefone.",
      sendDeletePhoneCodeFailed: "Falha ao enviar código de verificação de telefone",
      confirmDeleteNow: "Enviar solicitação de exclusão",
      deleteSuccess:
        "Solicitação de exclusão enviada. Fazer login dentro de 7 dias a cancelará.",
      deleteFailed: "Falha ao enviar solicitação de exclusão",
      deletePendingAt:
        "Solicitação de exclusão enviada. Horário programado para exclusão: {{date}}",
    },
    bindings: {
      title: "Aplicativos Autorizados",
      appId: "Nome do aplicativo",
      scopes: "Escopos",
      createdAt: "Autorizado em",
      authorizedAt: "Autorizado em",
      status: "Status",
      action: "Ação",
      viewDetails: "Detalhes",
      detailTitle: "Detalhes da autorização",
      siteName: "Site autorizado",
      requestedPermissions: "Permissões concedidas",
      accessStatus: "Status de acesso",
      reason: "Motivo",
      effectiveAt: "Data de vigência",
      expiresAt: "Data de expiração",
      accessStatusNormal: "Ativo",
      accessStatusRestricted: "Restrito",
      accessStatusBanned: "Bloqueado",
      scopeOpenIdTitle: "Confirme sua identidade",
      scopeOpenIdDesc:
        "Usado para confirmar que a conta logada realmente pertence a você e estabelecer a sessão básica de login.",
      scopeProfileTitle: "Acesse seu perfil público",
      scopeProfileDesc:
        "Inclui nome de usuário, avatar e outros dados públicos do perfil para exibição dentro do aplicativo.",
      scopeEmailTitle: "Acesse seu endereço de e-mail",
      scopeEmailDesc:
        "Usado para exibir o e-mail da sua conta ou enviar notificações e vincular sua conta quando necessário.",
      scopePhoneTitle: "Acesse seu número de telefone",
      scopePhoneDesc:
        "Usado para identificação da conta, notificações ou verificação de segurança quando necessário.",
      scopeGatewayReadTitle: "Acesse APIs de negócios protegidas",
      scopeGatewayReadDesc:
        "Permite que o aplicativo acesse recursos de API protegidos em seu nome após a autorização.",
      scopeCustomTitle: "Solicitando permissão: {{scope}}",
      scopeCustomDesc:
        "Este aplicativo está solicitando uma permissão de negócios adicional. Revise cuidadosamente antes de continuar.",
      revoke: "Revogar",
      batchRevoke: "Revogação em lote",
      batchRevokeConfirmTitle: "Confirmar revogação em lote?",
      batchRevokeConfirmDesc:
        "{{count}} autorizações selecionadas. Estes aplicativos precisarão solicitar consentimento novamente.",
    },
    help: {
      docsSearchPlaceholder: "Pesquisar na ajuda...",
      docsNoResults: "Nenhum resultado encontrado",
      docsOnThisPage: "Nesta página",
      docsCopyMarkdown: "Copiar Markdown",
      docsCopySuccess: "Copiado como Markdown",
      docsCopyFailed: "Falha ao copiar. Selecione e copie manualmente.",
      docsBackToAccount: "Voltar à central da conta",
      docsContactTipsHeading: "Avisos de suporte",
      docsSegmentParagraph: "Parágrafo",
      docsSegmentListItem: "Item da lista",
      docsSegmentTableRow: "Linha da tabela",
      docsSegmentCodeBlock: "Bloco de código",
      docsSegmentSection: "Seção",
      title: "Central de Ajuda",
      loginIssueTitle: "Não consegue fazer login",
      loginIssueDesc:
        "Se você não conseguir fazer login, primeiro confirme se está usando o método correto para a conta, como senha, código de e-mail, código de telefone ou passkey. Se um código de verificação for rejeitado, certifique-se de que é o mais recente e ainda dentro do período de validade. Se a conta for mostrada como congelada, pendente de ativação ou restrita de outra forma, o problema deve ser tratado por um administrador da plataforma. Se você enviou recentemente uma solicitação de exclusão de conta, o sistema também pode exigir confirmação de exclusão ou vínculo de telefone antes que o acesso seja restaurado.",
      protectTitle: "Proteja sua conta",
      protectDesc:
        "Habilite a autenticação de dois fatores o mais rápido possível e vincule passkeys em dispositivos confiáveis para reduzir o risco de comprometimento apenas com senha. Nunca compartilhe códigos de e-mail, códigos SMS ou códigos MFA com terceiros e não insira credenciais novamente em páginas em que não confia. Se você usar a mesma conta em vários dispositivos, revise regularmente logins recentes, passkeys vinculadas e aplicativos autorizados e remova dispositivos ou autorizações que não usa mais.",
      authIssueTitle: "Problemas de autorização",
      authIssueDesc:
        "Se um aplicativo parecer desconhecido, solicitar escopos incomuns ou você suspeitar que está abusando de sua conta, abra Aplicativos Autorizados para revisar seu horário de autorização, escopos concedidos e detalhes de integração, então revogue imediatamente se necessário. Após a revogação, o aplicativo não poderá mais acessar recursos protegidos com sua conta até que você faça login novamente e aprove uma nova solicitação de consentimento. Se o problema pode afetar toda a conta em vez de apenas um aplicativo, você também deve alterar sua senha, verificar suas configurações de MFA e revisar logins recentes e atividade de passkey.",
      contactTitle: "Entre em contato conosco",
      contactDesc:
        "Se precisar de assistência manual, você pode entrar em contato com o suporte da plataforma abaixo. Ao relatar um problema, inclua o e-mail da conta, a hora em que o problema ocorreu, capturas de tela de mensagens de erro, o método de login que estava usando e detalhes relevantes do dispositivo ou navegador para que o problema possa ser investigado mais rapidamente.",
      contactMainlandTitle: "China Continental",
      contactOverseasTitle: "No exterior",
      contactPersonLabel: "Pessoa de contato:",
      contactPhoneLabel: "Telefone:",
      contactEmailLabel: "E-mail:",
      contactHoursLabel: "Horário de suporte:",
      contactMainlandPersonValue: "YOUR_NAME",
      contactMainlandPhoneValue: "YOUR_PHONE_NUMBER",
      contactMainlandEmailValue: "YOUR_EMAIL",
      contactMainlandHoursValue: "Segunda - Sexta 09:00 - 18:00",
      contactOverseasPersonValue: "YOUR_NAME_Oversea",
      contactOverseasPhoneValue: "YOUR_PHONE_Oversea",
      contactOverseasEmailValue: "YOUR_EMAIL_Oversea",
      contactOverseasHoursValue: "Segunda - Sexta 09:00 - 18:00",
      contactRegionNotice:
        "Entre em contato com o canal de suporte para sua região primeiro. Se não tiver certeza de qual região se aplica, comece com o contato da China Continental para obter ajuda com o encaminhamento.",
      contactNotice:
        "Para problemas como contas congeladas, autorizações anormais, passkeys perdidas ou recuperação de exclusão, entre em contato com o administrador pelo número de telefone ou e-mail acima primeiro; se sua plataforma fornece um sistema oficial de tickets, quadro de avisos ou grupo de operações, siga aquele canal oficial primeiro.",
    },
  },
} as const;

export default locale;
