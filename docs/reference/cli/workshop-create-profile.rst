.. _ref_workshop_create-profile:


.. meta::
   :description: Reference documentation for the 'workshop create-profile' command

workshop create-profile
-----------------------

Create a workshop profile.

.. rubric:: Usage

.. code-block:: console

   $ workshop create-profile <NAME> [flags]

.. rubric:: Description

This command creates a profile in "~/.local/share/workshop/profiles".
A profile is a fragment of a workshop definition that is merged into
the definitions of workshops launched or refreshed with "--profile".
A profile named "default" is merged into every workshop.

Notes:

- SDKs are written as "name" or "name/track", for example "node/24".

- Edit the created file to set other fields such as "base" or "connections".

- Profiles are self-contained, so "connections" may only refer to SDKs
  the profile itself defines.

.. rubric:: Examples

Create a profile with two SDKs:

.. code-block:: console

   $ workshop create-profile --sdks opencode,node/24 dev-tools

Replace an existing profile:

.. code-block:: console

   $ workshop create-profile --force dev-tools


.. rubric:: Flags

--force

   Overwrite the profile if it exists.

--sdks

   Comma-separated SDKs to include, for example "opencode,node/24".

