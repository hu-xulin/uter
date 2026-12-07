# Document produit — Création de canal : logique d’interaction et logique métier

> Type de document : spécification produit (produit, développement, QA, exploitation)
> Source de vérité : arbre de code réel de la branche `main` d’Uter (inventaire du 2026-12-06), pas une proposition de conception
> Document associé : voir `CREATE-CHANNEL-SOP.md` dans le même répertoire pour les étapes opérationnelles ; le présent document explique « pourquoi cette conception et comment le système fonctionne »
> Langue : le fichier en chinois simplifié est le document maître ; les traductions en / zh-TW / fr / ru / ja / vi sont les fichiers `-<lang>` du même répertoire

---

## 1. Positionnement et objectifs

La création d’un canal connecte un fournisseur d’IA externe (amont) à la passerelle Uter afin que ses modèles puissent être tarifés, acheminés et facturés. Elle résout quatre problèmes :

1. **Connexion** : saisir en toute sécurité l’adresse et les identifiants amont, prendre en charge les clés gérées dans les Paramètres système, et éviter que les secrets n’atteignent le navigateur ou les journaux.
2. **Sélection** : récupérer les modèles du catalogue amont et laisser un opérateur choisir explicitement le périmètre servi (la sélection manuelle est la frontière absolue).
3. **Tarification** : obtenir les prix officiels et les prix du canal (vérification en lecture seule), configurer les règles de prix de vente et la fréquence de rafraîchissement automatique.
4. **Publication** : activer un canal du brouillon vers la production uniquement lorsque tous les modèles sélectionnés disposent d’une ligne de prix unique et facturable.

En une phrase : **la création est un assistant transactionnel qui accumule d’abord un brouillon, le complète étape par étape, puis passe un guichet unique avant publication ; si une étape ne satisfait pas la condition de facturation, le canal reste en brouillon et n’est jamais mis en ligne avec des prix incomplets.**

---

## 2. Rôles, point d’entrée et frontières

- **Entrée** : « Créer un canal » dans la liste des canaux → sélecteur de fournisseur → tiroir de configuration en six étapes.
- **Permissions** : la création exige `ChannelSensitiveWrite` ; les points de lecture seule comme l’aperçu des prix exigent seulement `ChannelRead`.
- **L’édition réutilise le même assistant** : création et édition suivent exactement les six mêmes étapes ; seule l’étiquette de l’action finale change (« Créer » / « Mettre à jour »). Cela garantit une branche d’interface cohérente pour chaque type de canal sur les deux parcours (`providerTargetFromChannelType` restaure uniformément la cible).
- **Cibles fournisseur (`ChannelProviderTarget`)** : `builtin` types intégrés, `plugin` plugins de tâche, `uterapi` Uter-API (slots d’identifiants multiples, création par groupe de facturation), `uterroute` Uter Route (piloté par catalogue, comptabilisation de tous les modèles).
- **Frontière des clés** : le navigateur ne détient jamais qu’une clé masquée ou un champ vide ; la vraie clé est conservée côté serveur dans les Paramètres système et réinjectée à la création du brouillon.

---

## 3. Modèle d’interaction en six étapes

L’assistant découpe la configuration en six sections (`channel-configuration.tsx`). Intention : chaque étape ne traite qu’une catégorie de décision, avec un état vérifiable et localisable indépendamment.

| Étape | Nom | Interaction utilisateur | Logique métier du système |
|---|---|---|---|
| 1 | Connecter le canal | Choisir le fournisseur, saisir nom/clé/groupe, remplir automatiquement l’URL API | Valider les champs de connexion ; réinjecter les identifiants gérés depuis les Paramètres système ; déterminer le mode multi-clés |
| 2 | Récupérer les modèles | Cliquer « Récupérer depuis l’amont », cocher les modèles à servir | Source de catalogue différente selon le type ; la sélection manuelle forme la frontière absolue |
| 3 | Récupérer les prix | Consulter le tableau comparatif prix officiel / prix du canal (lecture seule) | Récupération en direct + enrichissement par la chaîne de priorité des prix officiels ; afficher les raisons d’indisponibilité, aucune écriture |
| 4 | Configurer les prix | Choisir base de prix, type de base, règle de tarification, saisir la valeur et « Appliquer » | Mettre en attente un instantané de règle de tarification groupée ; seul l’applicage explicite prend effet, évitant « saisi mais non enregistré » |
| 5 | Mises à jour automatiques | Définir la stratégie de nombre de modèles, deux intervalles, cliquer « Enregistrer le rythme » ; maintenir activé | Mettre en attente un instantané de planification ; seul l’enregistrement explicite écrit, le changement d’onglet ne perd rien |
| 6 | Autres paramètres | Routage, traitement des requêtes, passage de champs, notes internes | Regrouper toutes les configurations avancées dans `other`, classées automatiquement par une table champ → section |
| Final | Soumettre | Cliquer « Créer le canal » | Brouillon → compléter config → écrire règles → publication atomique (voir §6) |

**État des étapes** : chaque section a quatre états `idle / configured / ready / error`, dérivés par `getChannelConfigurationState` des valeurs du formulaire et des erreurs de validation. L’étape connexion passe `ready` seulement si le nom est non vide, le type valide, une clé existe (ou est gérée) et aucune erreur de champ de connexion. Une erreur illumine à la fois la section et le bloc, servant au saut de focus — l’implémentation produit du « localiser l’erreur à l’étape exacte ».

---

## 4. Logique détaillée par étape

### 4.1 Étape 1 : Connecter le canal

- **Sélection du fournisseur** : le texte de l’option porte un numéro de type (ex. `type #64 / #65 / #17`) car un même nom affiché peut correspondre à plusieurs types ; le numéro lève l’ambiguïté.
- **Réinjection des identifiants gérés** : si la clé ou l’URL est vide, le serveur (`applyChannelProviderCredentialsDetailed`) lit les identifiants enregistrés du fournisseur dans les Paramètres système et les réinjecte, avec le Add Mode et le mode multi-clés — sinon le brouillon serait créé en mono-clé et enverrait des clés séparées par des retours à la ligne dans un seul en-tête Authorization, ce qui serait rejeté.
- **Mode multi-clés** : `IsMultiKey` est décidé à la création du brouillon pour éviter la dérive « créer puis corriger ».
- **Clé d’idempotence** : une clé stable est générée pour la durée de vie de l’assistant ; une nouvelle soumission réutilise les mêmes canaux sans duplication.

### 4.2 Étape 2 : Récupérer les modèles

- **Source du catalogue selon le type** : pour Uter-API, `/v1/models` liste tous les modèles visibles par la clé, mais **seuls les modèles dont `enable_groups` correspond au groupe de facturation choisi ont un prix de canal** ; pour Uter Route, le catalogue de prix `/api/pricing` fait autorité et un `/v1/models` brut est interdit ; pour Bailian, on distingue modèles amont ordinaires et extensions plugin, les deux devant être cochés.
- **La sélection manuelle est la frontière absolue** : la liste des modèles sélectionnés est la seule vérité de « ce que ce canal dessert ». Les synchronisations automatique / planifiée / catalogue ne peuvent que mettre à jour les attributs des modèles sélectionnés, jamais en ajouter ou en retirer. Exceptions : valeurs initiales si le canal n’a pas encore de modèles, ajout/retrait explicite par l’utilisateur, et opt-in explicite « synchroniser avec l’amont ».
- **Contrainte produit** : ne pas tout cocher puis soumettre aveuglément — l’étape 3 affiche le « nombre de modèles tarifés M » ; viser « N sélectionnés == M tarifés ».

### 4.3 Étape 3 : Récupérer les prix (lecture seule)

- **Comparaison à deux sources** : le prix officiel vient de la chaîne de priorité globale (site du fabricant → Models.dev → LiteLLM → candidat dérivé de l’amont), le prix du canal de l’offre du compte amont. Les deux identités sont strictement isolées et ne se complètent jamais mutuellement.
- **Raisons d’indisponibilité affichées** : référence expirée / en attente de vérification / aucune source / expression amont uniquement, avec l’expression de facturation affichée dans une colonne séparée. C’est la décision produit de « ne jamais promouvoir une expression en prix officiel » — l’expression est un contrat de facturation, pas un prix affiché par le fabricant.
- **Point de création** `/api/channel/price-preview` : reçoit les champs de connexion du formulaire, réutilise les fetchers en lecture seule de chaque fournisseur, et n’écrit aucun canal, ligne de prix ou version.
- **Point d’édition** `/api/channel/:id/price-preview` : le serveur résout les identifiants enregistrés par channelId pour récupérer les prix en direct ; le navigateur ne reçoit qu’une clé masquée et ne renvoie jamais d’identifiants ; aucune écriture non plus. Cela corrige la limitation du mode édition qui ne pouvait voir qu’un instantané historique sans rafraîchir les prix officiels.
- **Uter-API** : un aperçu de catalogue dédié affiche les prix par groupe de facturation courant, donnant une visibilité immédiate aux modèles nouvellement sélectionnés en édition.

### 4.4 Étape 4 : Configurer les prix

- **Trois décisions** : base de prix (officiel / canal), type de base (prix officiel / offre amont), règle de tarification (multiplicateur fixe / discount-plus, etc.) plus valeur.
- **« Appliquer » explicite** : saisir une valeur n’est qu’un brouillon ; seul le clic sur « Appliquer » écrit l’instantané `pricingSnapshot` dans le pipeline de soumission. Cela évite « saisi mais non enregistré, créé avec les valeurs par défaut ».
- **La validité de la règle est tranchée par le backend** : conflits de dimensions, plages de multiplicateur, limites de `discount_plus` et conflits réels de paliers sont tous arbitrés en Go ; le frontend n’applique que des contraintes d’interaction.
- **Exclusivité du discount-plus** : calculé sur les deux bases prix du canal et prix officiel, mutuellement exclusif avec la base « prix courant ».

### 4.5 Étape 5 : Mises à jour automatiques

- **Stratégie du nombre de modèles** : synchroniser avec l’amont / synchroniser avec la sélection manuelle. Seule la première est un opt-in explicite autorisant l’ajout/retrait automatique ; la seconde (par défaut) maintient la frontière manuelle.
- **Deux intervalles indépendants** : rafraîchissement du prix officiel et du prix du canal.
- **« Enregistrer le rythme » explicite** : comme le « Appliquer » de l’étape 4, un enregistrement indépendant ; le changement d’onglet ne le perd pas, mais sans enregistrement il n’est pas écrit.
- **Source de règle unique** : la tarification automatique ne lit que `batch_pricing_config` du canal ; les basis/mode/value cachés du plan n’interviennent pas ; aucune règle valide ou liste de modèles vide échoue en fermeture (fail-closed).

---

## 5. Différences selon le type de canal (vue produit)

| Axe | Uter-API (64) | Uter Route (65) | Bailian | Canal intégré générique |
|---|---|---|---|---|
| Création | Groupée par slots d’identifiants (une ligne par groupe) | Canal unique | Canal unique | Canal unique |
| Champ groupe | Oui, obligatoire | Non | Non | Non |
| Catalogue modèles | `/v1/models` + filtrage d’autorisation par groupe | Catalogue de prix `/api/pricing` (autorité) | Catalogue amont + sélection totale de second niveau pour les plugins | Catalogue amont |
| Stratégie nombre de modèles | Sync amont | Sync amont (comptabilisation complète) | Sync sélection manuelle | Selon config |
| Base de prix | Prix officiel | Prix du canal | Prix du canal | Selon config |
| Type de base | Prix officiel | Offre amont | Offre amont | Selon config |
| Conversion spéciale | Règle historique `1 RMB = 1 USD` (ce canal seulement, versionnée) | Aucune | RMB converti en USD au taux système | Aucune |
| Guichet de publication | Modèles de groupe non autorisés bloqués | Sélection vide interdite ; comptabilisation de tous les modèles en vente | Lignes review-only doivent converger | Vérification générique de facturabilité |

---

## 6. Machine à états de soumission et publication

### 6.1 Pipeline de soumission (création)

```
Sélection fournisseur → saisie connexion
  → [soumettre] créer/réutiliser brouillon (POST /channel/draft, idempotent)
  → synchroniser prix amont (provisionCreatedChannel)
  → écrire config de tarification groupée (saveChannelBatchPricingConfig)
  → appliquer tarification en attente (batchChannelModelPricing, dry_run=false)
  → écrire plan de mise à jour auto (setChannelPricingSchedule)
  → enregistrer identifiants console (si présents)
  → enregistrement final + publication (channelMutation → UpdateChannel / publish)
```

**Décisions produit clés** : le brouillon est créé à la soumission finale, pas pendant la saisie — un échec de synchronisation conserve le brouillon pour réessayer ; la clé d’idempotence traverse brouillon et enregistrement final ; les règles de prix, le plan et les identifiants console sont trois actions d’enregistrement indépendantes, tout échec conservant le brouillon sans publier de produit à moitié construit.

### 6.2 Branche de création groupée Uter-API

Uter-API n’emprunte pas le chemin mono-brouillon : `createUterAPIChannels` crée par slot d’identifiants. Chaque slot (groupe + clé + marque optionnelle) produit un canal ; un slot vide ou une clé manquante est bloqué avant soumission et ramène à l’étape 1. La marque n’est envoyée que si l’opérateur l’a explicitement modifiée ; sinon chaque groupe conserve son logo intégré.

### 6.3 Guichets de publication

`POST /channel/draft/:id/publish` décide dans cet ordre :

1. **Idempotence** : une nouvelle publication renvoie le même résultat sans répéter les effets ;
2. **Verrou de concurrence** : les publications concurrentes d’un même canal renvoient 409 plutôt que de se écraser ;
3. **Déjà publié** : retour du succès idempotent et reconstruction des abilities ;
4. **Marqueur brouillon** : un canal non-brouillon est refusé (`Only draft channels can be published`) ;
5. **Sélection vide** : Uter Route sans modèles sélectionnés est refusé ;
6. **Guichet de prix facturable** : chaque modèle sélectionné exige une ligne de prix unique, `configured`, avec expression de prix de vente et version valide ; sinon `CHANNEL_DRAFT_PRICING_NOT_BILLABLE` est renvoyé avec les noms et raisons (`PRICE_MISSING / SALE_PRICE_MISSING / PRICE_IDENTITY_AMBIGUOUS / PRICE_EXPRESSION_INVALID`).
7. **Succès** : `status=1`, marqueur brouillon effacé, `pricing_mode=CHANNEL_SCOPED_ACTIVE`, abilities reconstruites un à un depuis les modèles sélectionnés.

**HTTP 200 n’est pas un succès de publication** : les échecs de guichet sont renvoyés en couche métier comme `success=false` ; toujours lire le corps de la réponse.

### 6.4 Récupération après échec

- Échec de synchronisation : brouillon conservé, la réutilisation de la clé d’idempotence ;
- `PRICE_MISSING` : retirer les modèles non autorisés par les noms renvoyés, réappliquer les règles, republier ; ne jamais fabriquer de lignes de prix à la main ;
- Uter-API en échec de validation à la création reste à `status=0 / CHANNEL_SCOPED_PENDING` **sans marqueur brouillon** — ne pas appeler publish ; réparer via l’apply de tarification groupée, qui active automatiquement en cas de succès (`activated=true`) ;
- Échec de reconstruction du cache après publication : récupérer par nouvel essai idempotent, jamais revenir en arrière sur la version de la base.

---

## 7. Contrat de données et isolation des identités

- **Prix officiel / prix du canal / prix de vente ont des identités isolées** : le prix officiel vient de la chaîne de référence officielle indépendante, le prix du canal est l’offre du compte amont, le prix de vente est le résultat du calcul de règles. Les trois ne partagent pas un champ `price` ambigu et ne se complètent jamais.
- **L’expression de facturation n’est pas un prix officiel** : `billing_expr` est un contrat de facturation, les Tiers officiels sont les prix affichés par le fabricant ; les coefficients de l’expression ne doivent jamais être écrits dans les Tiers officiels.
- **Unicité de la ligne de prix** : chaque modèle sélectionné doit avoir une ligne unique `configured` ; les lignes historiques sont conservées et filtrées par la sélection courante, jamais supprimées pour une « synchronisation ».
- **Liste de vérification** : après publication, exiger simultanément `status=1`, brouillon effacé, `pricing_mode=CHANNEL_SCOPED_ACTIVE` et tous les modèles sélectionnés facturables dans l’audit de facturation.

---

## 8. Frontières et interdits produit

1. Ne jamais afficher ni persister une vraie clé dans le navigateur ; le masque est purement visuel.
2. Ne pas remplacer automatiquement les icônes, noms, descriptions ou paramètres de paiement saisis par l’exploitation.
3. Ne pas réécrire un canal en production avec l’état d’un brouillon : l’aperçu des prix en édition doit être en lecture seule.
4. Ne pas fabriquer de lignes de prix, assouplir des assertions ou modifier des faits métier pour passer un guichet de publication.
5. `status=3` (désactivation automatique) est un état d’exploitation ; aucun script ne doit le restaurer automatiquement.
6. Après création, filtrer par nom pour confirmer l’absence de canaux dupliqués.

---

## 9. Relations avec les autres flux

- **Édition** : même assistant en six étapes ; l’aperçu des prix en lecture seule passe par le point de serveur indexé par channelId ; aucune synchronisation de prix avant que l’opérateur ne clique sur Mettre à jour.
- **Mises à jour automatiques** : le `batch_pricing_config` et le plan mis en attente à la création sont la source de règle unique des rafraîchissements automatiques ultérieurs.
- **Surveillance** : ne valide que les modèles publiés, en vente et à prix valide ; ne participe pas à la création/édition.
- **Page de tarification** : ne consomme que les versions de prix et résultats de règles publiés par le backend ; ne recalcule jamais localement.
