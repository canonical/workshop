.. _how_use_profiles:

.. meta::
   :description: How-to guide on creating workshop profiles, merging them into
                 workshop definitions on launch and refresh, previewing the
                 result, and removing profiles.

How to use workshop profiles
============================

.. @tests in tests/main/profiles/task.yaml

A profile is a fragment of a workshop definition
that you keep outside any project
and merge into workshops when you launch or refresh them.
Use profiles for the tooling you want everywhere,
such as an editor SDK or a shared set of actions,
without repeating it in every :file:`workshop.yaml`.

Profiles are stored per user in
:file:`~/.local/share/workshop/profiles/<NAME>.yaml`.
The merge rules are described in :ref:`exp_workshop_profiles`.


Create a profile
----------------

Create a profile, optionally with SDKs:

.. code-block:: console

   $ workshop create-profile --sdks opencode,node/24 dev-tools

     "dev-tools" workshop profile created at ~/.local/share/workshop/profiles/dev-tools.yaml


An SDK written as :samp:`node/24` tracks the :samp:`24/stable` channel.
Open the file to add other fields, such as actions or connections:

.. code-block:: yaml
   :caption: dev-tools.yaml

   name: dev-tools
   sdks:
     - name: opencode
     - name: node
       channel: 24/stable
   actions:
     lint: npm run lint


A profile has to be valid on its own:
:samp:`connections` can only refer to SDKs the profile itself defines,
and :samp:`project-*` SDKs and :samp:`sketch` aren't allowed.
The :samp:`name` must match the file name.

To list profiles:

.. code-block:: console

   $ workshop profiles


To replace an existing profile, add :samp:`--force`.


Use a profile
-------------

List profiles after :samp:`--profile` when launching or refreshing:

.. code-block:: console

   $ workshop launch --profile=dev-tools,go dev


The workshop remembers its profiles;
:file:`workshop.yaml` itself is never changed.
A profile named :samp:`default` always applies to every workshop,
before the others.

On :command:`workshop refresh`,
|ws_markup| reads the profile files again,
so edits to a profile reach the workshop.
Without :samp:`--profile`, the workshop keeps its profiles;
with it, the listed profiles replace them:

.. code-block:: console

   $ workshop refresh --profile=go dev


If a profile is missing or invalid,
the refresh fails and the workshop is left untouched.


Preview the merged definition
-----------------------------

To see the result without changing anything,
add :samp:`--plan` to :command:`workshop launch` or :command:`workshop refresh`:

.. code-block:: console

   $ workshop launch --plan --profile=dev-tools dev


The command prints the merged definition.
If two sources set different values for the same field,
it fails and names the field and the sources.


Remove a profile
----------------

.. code-block:: console

   $ workshop remove-profile dev-tools


The command fails while any of your workshops uses the profile,
including :samp:`default`,
and lists them.
Remove those workshops
or refresh them with other profiles first.
